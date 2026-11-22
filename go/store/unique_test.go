package store

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsUniqueRecognizesBothDrivers(t *testing.T) {
	pgUnique := &pgconn.PgError{
		Code:     "23505",
		Severity: "ERROR",
		Message:  `duplicate key value violates unique constraint "sessions_pkey"`,
	}

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"PostgreSQL 唯一冲突", pgUnique, true},
		{"包了一层的 PostgreSQL 唯一冲突", fmt.Errorf("insert session: %w", pgUnique), true},
		{"PostgreSQL 别的约束错误", &pgconn.PgError{Code: "23503"}, false},
		{"普通错误", errors.New("boom"), false},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isUnique(tc.err); got != tc.want {
				t.Fatalf("isUnique(%v) = %v，期望 %v", tc.err, got, tc.want)
			}
		})
	}
}
