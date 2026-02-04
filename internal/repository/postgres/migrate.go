package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ApplyMigrations(ctx context.Context, pool *pgxpool.Pool, migrationsDir string) error {
	if pool == nil {
		return errors.New("pool is nil")
	}
	if strings.TrimSpace(migrationsDir) == "" {
		migrationsDir = "migrations"
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".sql") {
			files = append(files, filepath.Join(migrationsDir, name))
		}
	}

	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		sql := strings.TrimSpace(string(b))
		if sql == "" {
			continue
		}
		stmts := splitStatements(sql)
		for _, stmt := range stmts {
			if _, err := pool.Exec(ctx, stmt); err != nil {
				return err
			}
		}
	}

	return nil
}

func splitStatements(sql string) []string {
	var out []string
	var b strings.Builder
	inSingle := false

	flush := func() {
		s := strings.TrimSpace(b.String())
		if s != "" {
			out = append(out, s)
		}
		b.Reset()
	}

	for i := 0; i < len(sql); i++ {
		ch := sql[i]
		if ch == '\'' {
			if inSingle {
				if i+1 < len(sql) && sql[i+1] == '\'' {
					b.WriteByte(ch)
					b.WriteByte(ch)
					i++
					continue
				}
				inSingle = false
			} else {
				inSingle = true
			}
			b.WriteByte(ch)
			continue
		}

		if ch == ';' && !inSingle {
			flush()
			continue
		}

		b.WriteByte(ch)
	}

	flush()
	return out
}

