package konten

import (
	"context"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListVideo(ctx context.Context, page int) (row.Page, error) {
	return database.Paginate(r.from(ctx, "video").Order("id"), page, 25)
}

func (r *MySQLRepository) ListVideoAktif(ctx context.Context, tipe, jenis string) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "video").Where("status = 'YES' AND type = ? AND jenis = ?", tipe, jenis).Order("id"))
}

func (r *MySQLRepository) ListFloatingVideo(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "floating_video").Order("id"))
}

func (r *MySQLRepository) ListLinkFloatingAktif(ctx context.Context) ([]string, error) {
	link := []string{}
	err := r.from(ctx, "floating_video").Where("status = 1").Order("id").Pluck("link", &link).Error
	return link, err
}
