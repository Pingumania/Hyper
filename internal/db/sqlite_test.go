package db_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"hyper/internal/db"
)

func TestOpenUsesWAL(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "hyper.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	var mode string
	if err := sqlDB.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
}

// TestMigrateBacksUpBeforePendingMigrations adds one migration per start, as upgrades do.
func TestMigrateBacksUpBeforePendingMigrations(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	backups := filepath.Join(dir, "backups")
	sqlDB, err := db.Open(filepath.Join(dir, "hyper.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	migrations := fstest.MapFS{}
	copyFS(t, db.Migrations, migrations)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if err := db.Migrate(ctx, sqlDB, migrations, backups, start); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(backups); !os.IsNotExist(err) {
		t.Fatalf("fresh database was backed up")
	}

	if err := db.Migrate(ctx, sqlDB, migrations, backups, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(backups); !os.IsNotExist(err) {
		t.Fatalf("backed up with no pending migrations")
	}

	for i := 1; i <= 4; i++ {
		migrations[fmt.Sprintf("%05d_extra.sql", 9000+i)] = &fstest.MapFile{
			Data: fmt.Appendf(nil, "-- +goose Up\nCREATE TABLE extra%d (id INTEGER);\n", i),
		}
		if err := db.Migrate(ctx, sqlDB, migrations, backups, start.Add(time.Duration(i)*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := os.ReadDir(backups)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("%d backups, want 3", len(entries))
	}
	// The newest backup was taken right before extra4, so it has extra3 and not extra4.
	newest, err := db.Open(filepath.Join(backups, entries[2].Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer newest.Close()
	var tables []string
	rows, err := newest.Query("SELECT name FROM sqlite_master WHERE name LIKE 'extra%' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		rows.Scan(&n)
		tables = append(tables, n)
	}
	if fmt.Sprint(tables) != "[extra1 extra2 extra3]" {
		t.Errorf("newest backup tables = %v, want [extra1 extra2 extra3]", tables)
	}
}

func copyFS(t *testing.T, from fs.FS, to fstest.MapFS) {
	t.Helper()
	err := fs.WalkDir(from, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(from, path)
		to[path] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
