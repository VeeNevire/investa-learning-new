package berita

import (
	"context"
	"fmt"
	"time"

	"api-investalearning-go/internal/row"
)

type komentarRepository interface {
	KomentarBerita(ctx context.Context, id string) ([]row.Row, []row.Row, error)
	KomentarAda(ctx context.Context, id, idBerita any) (bool, error)
	SimpanKomentar(ctx context.Context, data map[string]any) error
	UbahLikeKomentar(ctx context.Context, data map[string]any, like int) error
}

func nilaiLike(value string) (int, bool) {
	switch value {
	case "true", "1":
		return 1, true
	case "false", "0":
		return 0, true
	}
	return 0, false
}

func waktuKomentar(t time.Time) string {
	t = t.Local()
	return fmt.Sprintf("%d/%d/%d %d:%d:%d", t.Month(), t.Day(), t.Year(), t.Hour(), t.Minute(), t.Second())
}

// SimpanKomentar menolak balasan yang induknya bukan di berita yang sama, karena tidak akan pernah tampil.
func (s *Service) SimpanKomentar(ctx context.Context, data map[string]any) error {
	if parent := data["id_parent"]; parent != nil {
		ada, err := s.KomentarAda(ctx, parent, data["id_berita"])
		if err != nil {
			return err
		}
		if !ada {
			return ErrParent
		}
	}
	return s.Repository.SimpanKomentar(ctx, data)
}

func (s *Service) DaftarKomentar(ctx context.Context, id string) ([]row.Row, error) {
	data, likes, err := s.KomentarBerita(ctx, id)
	if err != nil {
		return nil, err
	}
	return susunKomentar(data, likes), nil
}

// Kelompokkan dahulu karena balasan terbaru bisa muncul sebelum induknya.
func susunKomentar(data, likes []row.Row) []row.Row {
	roots := []row.Row{}
	replies := make(map[int][]row.Row)
	byID := make(map[int]row.Row, len(data))
	for _, item := range data {
		byID[item.Int("id")] = item
		if created, ok := item["created_at"].(row.Time); ok {
			item["created_at"] = waktuKomentar(time.Time(created))
		}
		item["like"], item["dislike"] = []row.Row{}, []row.Row{}
		if item["id_parent"] == nil {
			roots = append(roots, item)
		} else {
			parent := item.Int("id_parent")
			replies[parent] = append(replies[parent], item)
		}
	}
	for id, children := range replies {
		if parent := byID[id]; parent != nil {
			parent["reply"] = children
		}
	}
	for _, reaction := range likes {
		item := byID[reaction.Int("id_komentar")]
		if item == nil {
			continue
		}
		key := "dislike"
		if reaction.Int("isLike") == 1 {
			key = "like"
		}
		item[key] = append(item[key].([]row.Row), reaction)
	}
	return roots
}
