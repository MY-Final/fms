//go:build integration

package integration

import (
	"database/sql"
	"fmt"
	"path/filepath"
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

	// 模拟一个已经在 V10 的旧库：完整初始化后删除 Flyway 历史表。
	require.NoError(t, db.Migrate(dsn, migrations, 0))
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
	require.Equal(t, 29, tableCount)
}
