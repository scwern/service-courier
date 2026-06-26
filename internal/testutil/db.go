package testutil

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"service-courier/internal/config"
	"service-courier/internal/db"
)

const (
	testDBHost     = "localhost"
	testDBPort     = "5433"
	testDBUser     = "postgres"
	testDBPassword = "postgres"
	testDBName     = "service_courier_test"
)

func TestDatabaseURL() string {
	return "postgres://postgres:postgres@localhost:5433/service_courier_test?sslmode=disable"
}

func TestPostgresConfig() config.PostgresConfig {
	return config.PostgresConfig{
		Host:     testDBHost,
		Port:     testDBPort,
		User:     testDBUser,
		Password: testDBPassword,
		DB:       testDBName,
	}
}

func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx, TestPostgresConfig())
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func RunMigrations(t *testing.T) {
	t.Helper()

	sqlDB, err := sql.Open("pgx", TestDatabaseURL())
	if err != nil {
		t.Fatalf("open test database for migrations: %v", err)
	}

	t.Cleanup(func() {
		_ = sqlDB.Close()
	})
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}

	if err := goose.Up(sqlDB, migrationsDir(t)); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
}

func TruncateTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, `
	TRUNCATE delivery, couriers
	RESTART IDENTITY
	CASCADE
	`)
	if err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}
}

func migrationsDir(t *testing.T) string {
	t.Helper()

	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("get current file path")
	}

	projectRoot := filepath.Join(filepath.Dir(currentFile), "..", "..")
	return filepath.Join(projectRoot, "migrations")
}
