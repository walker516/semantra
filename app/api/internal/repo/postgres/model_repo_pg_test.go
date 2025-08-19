package postgres_test

import (
	"api/internal/core"
	"api/internal/repo/postgres"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func newModelRepo(t *testing.T) (core.ModelRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	require.NoError(t, os.Chdir("/app"))
	tmpl := filepath.Join("templates", "sql", "model", "queries.sql")

	repo := postgres.NewModelRepository(sqlx.NewDb(db, "sqlmock"), tmpl)
	t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()) })

	return repo, mock
}

func TestModelRepository_FindByID(t *testing.T) {
	t.Parallel()
	repo, mock := newModelRepo(t)

	mock.ExpectQuery(`(?i)SELECT`).WithArgs("abc").
		WillReturnRows(sqlmock.NewRows([]string{"st01_model_id", "st01_model_name"}).
			AddRow("abc", "test-model"))

	got, err := repo.FindByID(context.Background(), "abc")
	require.NoError(t, err)
	require.Equal(t, "abc", got.ID)
}

func TestModelRepository_List(t *testing.T) {
	t.Parallel()
	repo, mock := newModelRepo(t)

	mock.ExpectQuery(`(?i)SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"st01_model_id", "st01_model_name"}).
			AddRow("abc", "model-1").
			AddRow("def", "model-2"))

	results, err := repo.List(context.Background())
	require.NoError(t, err)
	require.Len(t, results, 2)
}
