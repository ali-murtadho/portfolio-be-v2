// Command migrate applies or rolls back golang-migrate SQL migrations for the
// Backend_API without requiring the standalone `migrate` CLI to be installed.
//
// It reads DATABASE_URL from the environment (loading a local .env file when
// present) and runs the migrations embedded under ./migrations.
//
// Usage:
//
//	go run ./cmd/migrate up        # apply all up migrations
//	go run ./cmd/migrate down 1    # roll back the last migration
//	go run ./cmd/migrate version   # print the current schema version
//	go run ./cmd/migrate force 1   # force the version (clear a dirty state)
package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("migrate: %v", err)
	}
}

func run() error {
	loadDotEnv(".env")

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set (check your .env)")
	}
	// golang-migrate's pgx/v5 driver expects a pgx5:// scheme.
	dsn = normalizeDSN(dsn)

	args := os.Args[1:]
	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}

	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("init migrator: %w", err)
	}
	defer m.Close()

	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		if len(args) > 1 {
			n, convErr := strconv.Atoi(args[1])
			if convErr != nil {
				return fmt.Errorf("invalid step count %q: %w", args[1], convErr)
			}
			err = m.Steps(-n)
		} else {
			err = m.Down()
		}
	case "version":
		v, dirty, vErr := m.Version()
		if vErr != nil {
			return vErr
		}
		fmt.Printf("version=%d dirty=%t\n", v, dirty)
		return nil
	case "force":
		if len(args) < 2 {
			return errors.New("force requires a version argument")
		}
		v, convErr := strconv.Atoi(args[1])
		if convErr != nil {
			return fmt.Errorf("invalid version %q: %w", args[1], convErr)
		}
		err = m.Force(v)
	default:
		return fmt.Errorf("unknown command %q (use up, down, version, or force)", cmd)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	log.Printf("migrate: %q completed", cmd)
	return nil
}

// normalizeDSN rewrites a postgres:// or postgresql:// DSN to the pgx5:// scheme
// expected by the golang-migrate pgx/v5 database driver.
func normalizeDSN(dsn string) string {
	if strings.HasPrefix(dsn, "postgresql://") {
		return "pgx5://" + strings.TrimPrefix(dsn, "postgresql://")
	}
	if strings.HasPrefix(dsn, "postgres://") {
		return "pgx5://" + strings.TrimPrefix(dsn, "postgres://")
	}
	return dsn
}

// loadDotEnv loads simple KEY=VALUE pairs from the given file into the process
// environment if they are not already set. Missing files are ignored so the
// command still works when configuration comes purely from the environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
