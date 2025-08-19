package postgres_test

import (
	"api/internal/core"
	"api/internal/repo/postgres"
	"api/pkg/testutil"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// --------------------------------------------------------
// Setup
// --------------------------------------------------------

func newFeatureRepo(t *testing.T) (core.FeatureRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	require.NoError(t, os.Chdir("/app"))
	tmpl := filepath.Join("templates", "sql", "feature", "queries.sql")

	repo := postgres.NewFeatureRepository(sqlx.NewDb(db, "sqlmock"), tmpl)

	t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()) })

	return repo, mock
}

// --------------------------------------------------------
// List
// --------------------------------------------------------

func TestFeatureRepository_List(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WithArgs(
					139.0, 35.0, 140.0, 36.0,
					139.0,
					"model-123",
					"model-123",
				).WillReturnRows(sqlmock.NewRows([]string{
					"st02_feature_id", "st01_model_id", "geom",
					"st02_props", "st02_obs_time",
					"st02_created_at", "st02_updated_at",
				}).
					AddRow("feat-1", "model-123", "{}", []byte(`{"foo":"bar"}`), nil, time.Now(), time.Now()).
					AddRow("feat-2", "model-123", "{}", []byte(`{"foo":"baz"}`), nil, time.Now(), time.Now()))
			},

			Call: func(repo core.FeatureRepository) (any, error) {
				bbox := [4]float64{139.0, 35.0, 140.0, 36.0}
				modelID := "model-123"
				return repo.List(context.Background(), core.FeatureListOptions{
					BBox:    &bbox,
					ModelID: &modelID,
				})
			},

			Check: func(t testutil.TestHelperT, got any) {
				feats := got.([]*core.Feature)
				require.Len(t, feats, 2)
				require.Equal(t, "feat-1", feats[0].ID)
				require.Equal(t, "model-123", feats[0].ModelID)
			},
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return repo.List(context.Background(), core.FeatureListOptions{})
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// FindByID
// --------------------------------------------------------

func TestFeatureRepository_FindByID(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WithArgs("abc").
					WillReturnRows(sqlmock.NewRows([]string{
						"st02_feature_id", "st01_model_id", "geom",
						"st02_props", "st02_obs_time",
						"st02_created_at", "st02_updated_at",
					}).AddRow("abc", "model-1", "{}", []byte("{}"), nil, time.Now(), time.Now()))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return repo.FindByID(context.Background(), "abc")
			},
			Check: func(t testutil.TestHelperT, got any) {
				feat := got.(*core.Feature)
				require.Equal(t, "abc", feat.ID)
			},
		},
		{
			Name: "not found",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WithArgs("abc").
					WillReturnRows(sqlmock.NewRows([]string{}))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return repo.FindByID(context.Background(), "abc")
			},
			WantErrStr: "not found",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// Create
// --------------------------------------------------------

func TestFeatureRepository_Create(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`INSERT`).WillReturnResult(sqlmock.NewResult(0, 1))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Create(context.Background(), &core.Feature{
					ID:      "abc",
					ModelID: "model-1",
					Geom:    "{}",
				})
			},
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`INSERT`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Create(context.Background(), &core.Feature{
					ID:      "abc",
					ModelID: "model-1",
					Geom:    "{}",
				})
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// Update
// --------------------------------------------------------

func TestFeatureRepository_Update(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`UPDATE`).WillReturnResult(sqlmock.NewResult(0, 1))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Update(context.Background(), &core.Feature{
					ID:    "abc",
					Props: map[string]any{"foo": "bar"},
				})
			},
		},
		{
			Name: "not found",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`UPDATE`).WillReturnResult(sqlmock.NewResult(0, 0))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Update(context.Background(), &core.Feature{
					ID:    "abc",
					Props: map[string]any{},
				})
			},
			WantErrStr: "not found",
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`UPDATE`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Update(context.Background(), &core.Feature{
					ID: "abc",
				})
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// Delete
// --------------------------------------------------------

func TestFeatureRepository_Delete(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`DELETE`).WillReturnResult(sqlmock.NewResult(0, 1))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Delete(context.Background(), "abc")
			},
		},
		{
			Name: "not found",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`DELETE`).WillReturnResult(sqlmock.NewResult(0, 0))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Delete(context.Background(), "abc")
			},
			WantErrStr: "not found",
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`DELETE`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.Delete(context.Background(), "abc")
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// AddTags
// --------------------------------------------------------

func TestFeatureRepository_AddTags(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`INSERT`).
					WithArgs("abc", pq.Array([]string{"tag-1", "tag-2"})). // ★ 引数を合わせる
					WillReturnResult(sqlmock.NewResult(0, 2))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.AddTags(context.Background(), "abc", []string{"tag-1", "tag-2"})
			},
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`INSERT`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.AddTags(context.Background(), "abc", []string{"tag-1"})
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// RemoveTags
// --------------------------------------------------------

func TestFeatureRepository_RemoveTags(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`DELETE`).WillReturnResult(sqlmock.NewResult(0, 1))
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.RemoveTags(context.Background(), "abc")
			},
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectExec(`DELETE`).WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return nil, repo.RemoveTags(context.Background(), "abc")
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}

// --------------------------------------------------------
// ListTags
// --------------------------------------------------------

func TestFeatureRepository_ListTags(t *testing.T) {
	t.Parallel()

	testutil.RunRepoCases(t, []testutil.RepoCase[core.FeatureRepository]{
		{
			Name: "success",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WithArgs("abc").
					WillReturnRows(sqlmock.NewRows([]string{
						"st03_tag_id", "st03_tag_name", // ★ 実カラム名に合わせる
					}).
						AddRow("tag-1", "Tag One").
						AddRow("tag-2", "Tag Two"))
			},

			Call: func(repo core.FeatureRepository) (any, error) {
				return repo.ListTags(context.Background(), "abc")
			},
			Check: func(t testutil.TestHelperT, got any) {
				tags := got.([]*core.Tag)
				require.Len(t, tags, 2)
				require.Equal(t, "tag-1", tags[0].ID)
			},
		},
		{
			Name: "db error",
			MockExpect: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT`).WithArgs("abc").
					WillReturnError(sqlmock.ErrCancelled)
			},
			Call: func(repo core.FeatureRepository) (any, error) {
				return repo.ListTags(context.Background(), "abc")
			},
			WantErrStr: "cancel",
		},
	}, newFeatureRepo)
}
