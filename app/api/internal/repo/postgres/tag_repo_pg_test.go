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

func newTagRepo(t *testing.T) (core.TagRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	require.NoError(t, os.Chdir("/app"))
	tmpl := filepath.Join("templates", "sql", "tag", "queries.sql")

	repo := postgres.NewTagRepository(sqlx.NewDb(db, "sqlmock"), tmpl)
	t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()) })

	return repo, mock
}

func TestTagRepository_FindByID(t *testing.T) {
	t.Parallel()
	repo, mock := newTagRepo(t)

	mock.ExpectQuery(`(?i)SELECT`).WithArgs("abc").
		WillReturnRows(sqlmock.NewRows([]string{"st03_tag_id", "st03_tag_name"}).
			AddRow("abc", "tag-1"))

	got, err := repo.FindByID(context.Background(), "abc")
	require.NoError(t, err)
	require.Equal(t, "abc", got.ID)
	require.Equal(t, "tag-1", got.Name)
}

func TestTagRepository_Create(t *testing.T) {
	t.Parallel()
	repo, mock := newTagRepo(t)

	mock.ExpectExec(`(?i)INSERT`).WithArgs("abc", "tag-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Create(context.Background(), &core.Tag{
		ID:   "abc",
		Name: "tag-1",
	})
	require.NoError(t, err)
}

func TestTagRepository_List(t *testing.T) {
	t.Parallel()
	repo, mock := newTagRepo(t)

	mock.ExpectQuery(`(?i)SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"st03_tag_id", "st03_tag_name"}).
			AddRow("tag-1", "Tag One").
			AddRow("tag-2", "Tag Two"))

	results, err := repo.List(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Equal(t, "tag-1", results[0].ID)
	require.Equal(t, "Tag One", results[0].Name)
}
