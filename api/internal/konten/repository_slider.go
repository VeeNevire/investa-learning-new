package konten

import (
	"context"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListSlider(ctx context.Context, page int) (row.Page, error) {
	return database.Paginate(r.from(ctx, "t_image_slide").Order("no_image"), page, 15)
}

func (r *MySQLRepository) ListSliderAktif(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "t_image_slide").Where("status_image = 1").Order("no_image"))
}
