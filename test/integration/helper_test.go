//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"fms-go/internal/common/id"
	"fms-go/internal/platform/db"
)

var (
	testDB       *gorm.DB
	testDatabase = envOr("IT_MYSQL_DATABASE", "fms_go_it")
	testHost     = envOr("IT_MYSQL_HOST", "127.0.0.1")
	testPort     = envOr("IT_MYSQL_PORT", "3306")
	testUser     = envOr("IT_MYSQL_USER", "root")
	testPassword = envOr("IT_MYSQL_PASSWORD", "root")
	setupErr     error
)

func TestMain(m *testing.M) {
	setupErr = setup()
	code := 0
	if setupErr == nil {
		code = m.Run()
	}
	if testDB != nil {
		if sqlDB, err := testDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
	if setupErr != nil {
		fmt.Fprintf(os.Stderr, "integration setup skipped: %v\n", setupErr)
	}
	os.Exit(code)
}

func setup() error {
	adminDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=true&multiStatements=true",
		testUser, testPassword, testHost, testPort)
	admin, err := sql.Open("mysql", adminDSN)
	if err != nil {
		return err
	}
	defer admin.Close()
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + testDatabase + "`"); err != nil {
		return err
	}
	if _, err := admin.Exec("CREATE DATABASE `" + testDatabase +
		"` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci"); err != nil {
		return err
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&multiStatements=true&loc=Asia%%2FShanghai",
		testUser, testPassword, testHost, testPort, testDatabase)
	migrations, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		return err
	}
	if err := db.Migrate(dsn, migrations, 0); err != nil {
		return err
	}
	gdb, err := db.Open(dsn)
	if err != nil {
		return err
	}
	testDB = gdb
	return id.Init(2, 2)
}

func requireDB(t *testing.T) {
	t.Helper()
	if setupErr != nil || testDB == nil {
		t.Skip("integration database unavailable: " + errorText(setupErr))
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func testContext(tenantID int64) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	_ = cancel
	return ctx
}
