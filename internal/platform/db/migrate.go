package db

import (
	"context"
	"database/sql"
	"fmt"
	"hash/crc32"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// 与 Flyway 完全兼容的迁移器。
//
// 新库：按 V1..Vn 顺序执行，并写入 flyway_schema_history。
// 已有库：历史表为空但业务表已存在时，按约定 baseline 到 V10，绝不重复执行 V1-V10。
// 以后新增迁移从 V11 开始；脚本一旦执行过，不再修改。

var migrationName = regexp.MustCompile(`^V(\d+)__([A-Za-z0-9_\-]+)\.sql$`)

type migration struct {
	Version     int
	Description string
	Script      string
	Path        string
	Checksum    int32
}

// Migrate 执行迁移。baselineVersion=0 表示新库；>0 表示已有库 baseline 到该版本。
func Migrate(dsn, dir string, baselineVersion int) error {
	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// 多实例串行执行，避免重复建表。
	if _, err := sqlDB.ExecContext(ctx, "SELECT GET_LOCK('fms:migrate', 60)"); err != nil {
		return fmt.Errorf("acquire migrate lock: %w", err)
	}
	defer func() { _, _ = sqlDB.ExecContext(context.Background(), "SELECT RELEASE_LOCK('fms:migrate')") }()

	files, err := loadMigrations(dir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %s", dir)
	}
	if err := ensureHistory(ctx, sqlDB); err != nil {
		return err
	}
	applied, err := appliedVersions(ctx, sqlDB)
	if err != nil {
		return err
	}

	if len(applied) == 0 && baselineVersion > 0 {
		if err := insertBaseline(ctx, sqlDB, baselineVersion); err != nil {
			return err
		}
		slog.Info("database baselined", "version", baselineVersion)
		applied[baselineVersion] = true
	}

	for _, m := range files {
		if applied[m.Version] {
			if recorded, err := checksumOf(ctx, sqlDB, m.Version); err == nil && recorded != nil && *recorded != m.Checksum {
				return fmt.Errorf("migration V%d checksum mismatch: db=%d file=%d", m.Version, *recorded, m.Checksum)
			}
			continue
		}
		if baselineVersion > 0 && m.Version <= baselineVersion {
			continue
		}
		rank, err := nextRank(ctx, sqlDB)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(m.Path)
		if err != nil {
			return err
		}
		start := time.Now()
		if _, err := sqlDB.ExecContext(ctx, string(content)); err != nil {
			return fmt.Errorf("apply %s: %w", m.Script, err)
		}
		elapsed := int(time.Since(start).Milliseconds())
		_, err = sqlDB.ExecContext(ctx, `INSERT INTO flyway_schema_history
			(installed_rank, version, description, type, script, checksum, installed_by, installed_on, execution_time, success)
			VALUES (?, ?, ?, 'SQL', ?, ?, 'fms-go', NOW(), ?, 1)`,
			rank, m.Version, m.Description, m.Script, m.Checksum, elapsed)
		if err != nil {
			return fmt.Errorf("record %s: %w", m.Script, err)
		}
		slog.Info("migration applied", "version", m.Version, "script", m.Script, "ms", elapsed)
	}
	return nil
}

func loadMigrations(dir string) ([]migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var list []migration
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		matches := migrationName.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}
		version, _ := strconv.Atoi(matches[1])
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		list = append(list, migration{
			Version:     version,
			Description: strings.ReplaceAll(matches[2], "_", " "),
			Script:      entry.Name(),
			Path:        path,
			Checksum:    flywayChecksum(content),
		})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Version < list[j].Version })
	return list, nil
}

// flywayChecksum 与 Flyway ChecksumCalculator 一致：逐行解码、忽略换行符，CRC32。
func flywayChecksum(content []byte) int32 {
	crc := crc32.NewIEEE()
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	for _, line := range strings.Split(text, "\n") {
		_, _ = crc.Write([]byte(line))
	}
	return int32(crc.Sum32())
}

func ensureHistory(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS flyway_schema_history (
		installed_rank INT NOT NULL,
		version VARCHAR(50),
		description VARCHAR(200) NOT NULL,
		type VARCHAR(20) NOT NULL,
		script VARCHAR(1000) NOT NULL,
		checksum INT,
		installed_by VARCHAR(100) NOT NULL,
		installed_on TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		execution_time INT NOT NULL,
		success TINYINT(1) NOT NULL,
		PRIMARY KEY (installed_rank),
		INDEX flyway_schema_history_s_idx (success)
	) ENGINE=InnoDB`)
	return err
}

func appliedVersions(ctx context.Context, db *sql.DB) (map[int]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM flyway_schema_history WHERE success = 1 AND version IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		if n, err := strconv.Atoi(version); err == nil {
			out[n] = true
		}
	}
	return out, rows.Err()
}

func checksumOf(ctx context.Context, db *sql.DB, version int) (*int32, error) {
	var checksum sql.NullInt32
	err := db.QueryRowContext(ctx,
		`SELECT checksum FROM flyway_schema_history WHERE version = ? AND success = 1 LIMIT 1`, version).
		Scan(&checksum)
	if err != nil {
		return nil, err
	}
	if !checksum.Valid {
		return nil, nil
	}
	return &checksum.Int32, nil
}

func nextRank(ctx context.Context, db *sql.DB) (int, error) {
	var rank sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT MAX(installed_rank) FROM flyway_schema_history`).Scan(&rank); err != nil {
		return 0, err
	}
	if !rank.Valid {
		return 1, nil
	}
	return int(rank.Int64) + 1, nil
}

func insertBaseline(ctx context.Context, db *sql.DB, version int) error {
	rank, err := nextRank(ctx, db)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO flyway_schema_history
		(installed_rank, version, description, type, script, checksum, installed_by, installed_on, execution_time, success)
		VALUES (?, ?, 'existing schema before Flyway', 'BASELINE', '<< Flyway Baseline >>', NULL, 'fms-go', NOW(), 0, 1)`,
		rank, version)
	return err
}

// HasTable 用于启动时判断数据库是不是空库（决定 baseline 还是全量迁移）。
func HasTable(ctx context.Context, dsn string, table string) (bool, error) {
	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return false, err
	}
	defer sqlDB.Close()
	var count int
	err = sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?`,
		table).Scan(&count)
	return count > 0, err
}

// EnsureDatabase 在目标库不存在时创建它（utf8mb4 / utf8mb4_general_ci）。
func EnsureDatabase(dsn, host, port, user, password, database string) error {
	if database == "" {
		return nil
	}
	serverDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=true&multiStatements=true", user, password, host, port)
	sqlDB, err := sql.Open("mysql", serverDSN)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	_, err = sqlDB.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", database))
	return err
}
