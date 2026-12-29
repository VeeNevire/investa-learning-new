package sertifikat

import (
	"context"

	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListTtd(ctx context.Context) ([]row.Row, error) {
	return r.listAktif(ctx, &model.TandaTangan{})
}

func (r *MySQLRepository) ListTtd2(ctx context.Context) ([]row.Row, error) {
	return r.listAktif(ctx, &model.TandaTangan2{})
}

func (r *MySQLRepository) FindTtd(ctx context.Context, id int) (row.Row, error) {
	return r.find(ctx, &model.TandaTangan{}, id)
}

func (r *MySQLRepository) InsertTtd(ctx context.Context, values map[string]any) error {
	return r.insertKeduanya(ctx, &model.TandaTangan{}, &model.TandaTangan2{}, values)
}

func (r *MySQLRepository) UpdateTtd(ctx context.Context, id int, values map[string]any) error {
	return r.updateKeduanya(ctx, &model.TandaTangan{}, &model.TandaTangan2{}, id, values)
}
