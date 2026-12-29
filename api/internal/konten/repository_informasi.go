package konten

import (
	"context"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListRunningText(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "running_text").Select("id, text, status").Order("created_at DESC"))
}

func (r *MySQLRepository) ListRunningTextAktif(ctx context.Context) (teks []string, err error) {
	err = r.from(ctx, "running_text").Where("status = 'true'").Order("created_at DESC").Pluck("text", &teks).Error
	return teks, err
}

func (r *MySQLRepository) ListInformasi(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "info").Where("idg = ?", idg).Order("id"))
}

func (r *MySQLRepository) ListBukuTamu(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "bukutamu").Order("id_btamu DESC"))
}
