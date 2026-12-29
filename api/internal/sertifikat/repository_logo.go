package sertifikat

import (
	"context"

	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListLogo(ctx context.Context) ([]row.Row, error) {
	return r.listAktif(ctx, &model.Logo{})
}

func (r *MySQLRepository) ListLogo2(ctx context.Context) ([]row.Row, error) {
	return r.listAktif(ctx, &model.Logo2{})
}

func (r *MySQLRepository) FindLogo(ctx context.Context, id int) (row.Row, error) {
	return r.find(ctx, &model.Logo{}, id)
}

func (r *MySQLRepository) InsertLogo(ctx context.Context, values map[string]any) error {
	return r.insertKeduanya(ctx, &model.Logo{}, &model.Logo2{}, values)
}

func (r *MySQLRepository) UpdateLogo(ctx context.Context, id int, values map[string]any) error {
	return r.updateKeduanya(ctx, &model.Logo{}, &model.Logo2{}, id, values)
}
