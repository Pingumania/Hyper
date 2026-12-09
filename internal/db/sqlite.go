// Package db opens Hyper's SQLite database, runs its migrations and holds the sqlc-generated queries.
package db

//go:generate go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate -f ../../sqlc.yaml

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pressly/goose/v3"
	"modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embedded embed.FS

// Migrations holds Hyper's goose migration files.
var Migrations, _ = fs.Sub(embedded, "migrations")

// registerFold adds fold(), which lowercases any script for name matching, since SQLite's lower() folds only ASCII.
var registerFold = sync.OnceValue(func() error {
	return sqlite.RegisterDeterministicScalarFunction("fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		s, _ := args[0].(string)
		return strings.ToLower(s), nil
	})
})

// KeepBackups is how many pre-migration backups stay on disk.
const KeepBackups = 3

// Open opens the SQLite file at path in WAL mode with foreign keys on; transactions take the write lock at BEGIN so concurrent writers wait instead of failing with SQLITE_BUSY.
func Open(path string) (*sql.DB, error) {
	if err := registerFold(); err != nil {
		return nil, fmt.Errorf("register fold: %w", err)
	}
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_txlock=immediate"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return sqlDB, nil
}

// Migrate applies pending migrations, first backing up an existing schema with VACUUM INTO to backupDir (newest KeepBackups kept).
func Migrate(ctx context.Context, sqlDB *sql.DB, migrations fs.FS, backupDir string, now time.Time) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, sqlDB, migrations)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	pending, err := p.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if !pending {
		return nil
	}
	version, err := p.GetDBVersion(ctx)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if version > 0 {
		if err := backup(ctx, sqlDB, backupDir, now); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func backup(ctx context.Context, sqlDB *sql.DB, dir string, now time.Time) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	path := filepath.Join(dir, "hyper-"+now.UTC().Format("20060102T150405.000000000Z")+".db")
	if _, err := sqlDB.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return fmt.Errorf("backup to %s: %w", path, err)
	}
	return pruneBackups(dir)
}

func pruneBackups(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("prune backups: %w", err)
	}
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "hyper-") && strings.HasSuffix(e.Name(), ".db") {
			names = append(names, e.Name())
		}
	}
	// Names embed a fixed-width UTC timestamp, so lexical order is age order.
	slices.Sort(names)
	for len(names) > KeepBackups {
		if err := os.Remove(filepath.Join(dir, names[0])); err != nil {
			return fmt.Errorf("prune backups: %w", err)
		}
		names = names[1:]
	}
	return nil
}
