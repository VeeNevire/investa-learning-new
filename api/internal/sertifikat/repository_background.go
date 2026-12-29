package sertifikat

import (
	"context"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListBackground(ctx context.Context) ([]row.Row, error) {
	return r.listAktif(ctx, &model.Background{})
}

func (r *MySQLRepository) FindBackground(ctx context.Context, id int) (row.Row, error) {
	return r.find(ctx, &model.Background{}, id)
}

func (r *MySQLRepository) InsertBackground(ctx context.Context, values map[string]any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.Background{}), values)
	return err
}

func (r *MySQLRepository) UpdateBackground(ctx context.Context, id int, values map[string]any) error {
	return r.update(ctx, &model.Background{}, id, values)
}
