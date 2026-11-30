//go:build integration

package integration

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"fms-go/internal/platform/db"
)

func TestBaselineExistingDatabase(t *testing.T) {
	requireDB(t)
	database := "fms_go_baseline"
	adminDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=true&multiStatements=true",
		testUser, testPassword, testHost, testPort)
	admin, err := sql.Open("mysql", adminDSN)
	require.NoError(t, err)
	defer admin.Close()
	_, _ = admin.Exec("DROP DATABASE IF EXISTS `" + database + "`")
	_, err = admin.Exec("CREATE DATABASE `" + database + "` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci")
	require.NoError(t, err)
	defer func() { _, _ = admin.Exec("DROP DATABASE IF EXISTS `" + database + "`") }()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&multiStatements=true&loc=Asia%%2FShanghai",
		testUser, testPassword, testHost, testPort, database)
	migrations, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	require.NoError(t, err)

	// 模拟一个真实的旧库：只执行 V1-V10，得到 V10 的 schema。
	// 不能先全量迁移再 baseline，否则 V11 之后不幂等的 ALTER 会被重复执行。
	baselineMigrations := t.TempDir()
	copyMigrationsUpTo(t, migrations, baselineMigrations, 10)
	require.NoError(t, db.Migrate(dsn, baselineMigrations, 0))

	sqlDB, err := sql.Open("mysql", dsn)
	require.NoError(t, err)
	defer sqlDB.Close()
	_, err = sqlDB.Exec("DROP TABLE flyway_schema_history")
	require.NoError(t, err)
	_, err = sqlDB.Exec("UPDATE sys_user SET nickname = 'baseline-kept' WHERE id = 1")
	require.NoError(t, err)

	// 切换工具后按约定 baseline 到 V10，不应重复执行 V1-V10，也不能丢数据。
	require.NoError(t, db.Migrate(dsn, migrations, 10))

	var count int
	require.NoError(t, sqlDB.QueryRow("SELECT COUNT(*) FROM flyway_schema_history WHERE type = 'BASELINE' AND version = '10'").Scan(&count))
	require.Equal(t, 1, count)

	var nickname string
	require.NoError(t, sqlDB.QueryRow("SELECT nickname FROM sys_user WHERE id = 1").Scan(&nickname))
	require.Equal(t, "baseline-kept", nickname)

	var tableCount int
	require.NoError(t, sqlDB.QueryRow(`SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name NOT LIKE 'flyway%'`).Scan(&tableCount))
	// 与全量迁移得到的库对比，避免以后新增迁移时又要手改这个数字。
	var expectedTables int
	require.NoError(t, testDB.Raw(`SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name NOT LIKE 'flyway%'`).Scan(&expectedTables).Error)
	require.Equal(t, expectedTables, tableCount)
}

// copyMigrationsUpTo 把 V1..V{N} 的迁移文件复制到临时目录，用于构造指定版本的旧库。
func copyMigrationsUpTo(t *testing.T, src, dst string, maxVersion int) {
	t.Helper()
	entries, err := os.ReadDir(src)
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		version, ok := migrationVersion(entry.Name())
		if !ok || version > maxVersion {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, entry.Name()))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dst, entry.Name()), data, 0o644))
	}
}

func migrationVersion(name string) (int, bool) {
	if !strings.HasPrefix(name, "V") {
		return 0, false
	}
	rest := name[1:]
	end := strings.Index(rest, "__")
	if end <= 0 {
		return 0, false
	}
	version, err := strconv.Atoi(rest[:end])
	if err != nil {
		return 0, false
	}
	return version, true
}
