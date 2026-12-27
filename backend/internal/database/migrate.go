package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Migrate menjalankan migrasi. up=true: semua yang belum diterapkan.
// up=false: membatalkan satu migrasi terakhir.
// db harus dibuka dengan multiStatements=true.
func Migrate(ctx context.Context, db *sql.DB, files fs.FS, up bool) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var locked sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('filemaster_migrate', 10)").Scan(&locked); err != nil || locked.Int64 != 1 {
		return errors.Join(errors.New("migrasi lain sedang berjalan atau lock gagal"), err)
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), "SELECT RELEASE_LOCK('filemaster_migrate')")

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(100) PRIMARY KEY, dirty BOOLEAN NOT NULL)`); err != nil {
		return err
	}
	applied := map[string]bool{}
	rows, err := conn.QueryContext(ctx, "SELECT version, dirty FROM schema_migrations")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		var dirty bool
		if err := rows.Scan(&v, &dirty); err != nil {
			return err
		}
		// DDL MySQL tidak transaksional: migrasi setengah jalan harus diperiksa manual.
		if dirty {
			return fmt.Errorf("migrasi %s gagal sebelumnya; perbaiki manual lalu hapus barisnya di schema_migrations", v)
		}
		applied[v] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}

	names, err := fs.Glob(files, "*.up.sql")
	if err != nil {
		return err
	}
	if !up {
		slices.Reverse(names)
	}
	for _, name := range names {
		version := strings.TrimSuffix(name, ".up.sql")
		if applied[version] == up {
			continue
		}
		file, mark, done := name,
			"INSERT INTO schema_migrations VALUES (?, TRUE)",
			"UPDATE schema_migrations SET dirty = FALSE WHERE version = ?"
		if !up {
			file = version + ".down.sql"
			mark = "UPDATE schema_migrations SET dirty = TRUE WHERE version = ?"
			done = "DELETE FROM schema_migrations WHERE version = ?"
		}
		body, err := fs.ReadFile(files, file)
		if err != nil {
			return err
		}
		for i, q := range []string{mark, string(body), done} {
			args := []any{version}
			if i == 1 {
				args = nil
			}
			if _, err := conn.ExecContext(ctx, q, args...); err != nil {
				return fmt.Errorf("migrasi %s: %w", file, err)
			}
		}
		if !up {
			break
		}
	}
	return nil
}
