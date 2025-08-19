package postgres

import (
	"api/internal/core"
	"api/pkg/errmsg"
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// pgTagRepo implements core.TagRepository.
type pgTagRepo struct {
	*PG
}

func NewTagRepository(db *sqlx.DB, tmplPath string) core.TagRepository {
	return &pgTagRepo{
		PG: NewPG(db, tmplPath),
	}
}

func (r *pgTagRepo) FindByID(ctx context.Context, id string) (*core.Tag, error) {
	params := map[string]any{"TagID": id}
	var tag core.Tag

	err := r.query(ctx, "FindTagByID", params, func(rows *sqlx.Rows) error {
		if rows.Next() {
			if err := rows.StructScan(&tag); err != nil {
				return errmsg.Wrap("ERR_INTERNAL_SERVER", "scan failed", err)
			}
			return nil
		}
		return errmsg.New("ERR_NOT_FOUND", fmt.Sprintf("Tag %s not found", id))
	})
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *pgTagRepo) Create(ctx context.Context, t *core.Tag) error {
	params := map[string]any{
		"TagID":   t.ID,
		"TagName": t.Name,
	}
	_, err := r.exec(ctx, "CreateTag", params)
	return err
}

func (r *pgTagRepo) List(ctx context.Context, label *string) ([]*core.Tag, error) {
	params := map[string]any{"Label": label}
	var results []*core.Tag

	err := r.query(ctx, "ListTags", params, func(rows *sqlx.Rows) error {
		for rows.Next() {
			var tag core.Tag
			if err := rows.StructScan(&tag); err != nil {
				return errmsg.Wrap("ERR_INTERNAL_SERVER", "scan failed", err)
			}
			results = append(results, &tag)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}
