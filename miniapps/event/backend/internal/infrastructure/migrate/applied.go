package migrate

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type queryFunc func(ctx context.Context, sql string, args ...any) (pgx.Rows, error)

// appliedVersions は、適用済みのバージョンの集合を返す。
func appliedVersions(ctx context.Context, query queryFunc) (map[string]bool, error) {
	rows, err := query(ctx, `SELECT version FROM event_schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applied := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}
