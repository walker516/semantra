package postgres

import (
	"api/internal/core"
	"api/pkg/errmsg"
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// pgModelRepo implements core.ModelRepository.
type pgModelRepo struct {
	*PG
}

func NewModelRepository(db *sqlx.DB, tmplPath string) core.ModelRepository {
	return &pgModelRepo{
		PG: NewPG(db, tmplPath),
	}
}

func (r *pgModelRepo) FindByID(ctx context.Context, id string) (*core.Model, error) {
	params := map[string]any{"ModelID": id}
	var model core.Model

	err := r.query(ctx, "FindModelByID", params, func(rows *sqlx.Rows) error {
		if rows.Next() {
			if err := rows.StructScan(&model); err != nil {
				return errmsg.Wrap("ERR_INTERNAL_SERVER", "scan failed", err)
			}
			return nil
		}
		return errmsg.New("ERR_NOT_FOUND", fmt.Sprintf("Model %s not found", id))
	})
	if err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *pgModelRepo) List(ctx context.Context) ([]*core.Model, error) {
	var results []*core.Model

	err := r.query(ctx, "ListModels", nil, func(rows *sqlx.Rows) error {
		for rows.Next() {
			var model core.Model
			if err := rows.StructScan(&model); err != nil {
				return errmsg.Wrap("ERR_INTERNAL_SERVER", "scan failed", err)
			}
			results = append(results, &model)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}
