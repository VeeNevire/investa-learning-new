package konten

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"api-investalearning-go/internal/httpx"
)

type repoPalsu struct {
	Repository
	menulis int
}

func (r *repoPalsu) Update(context.Context, Tabel, any, map[string]any) (int64, error) {
	r.menulis++
	return 1, nil
}
func (r *repoPalsu) Delete(context.Context, Tabel, any) (int64, error) {
	r.menulis++
	return 1, nil
}

func TestTulisMenolakIDTidakSah(t *testing.T) {
	for _, pola := range []string{
		"POST admin/slider/updatestatus?status=1&no_image=", "POST admin/slider/update_slider?file_name=a&no_image=",
		"POST admin/runningtext/toggle?status=true&id=", "POST admin/informasi/UpdateInformasi?judul=a&id=",
		"GET admin/informasi/DeleteInformasi/", "POST admin/materi/UpdateStatus?status=1&no_materi=",
		"POST admin/peraturan/UpdatePeraturan?topik=a&no_materi=", "POST admin/video/UpdateStatus?status=YES&id=",
		"POST admin/video/UpdateVideo?title=a&id=", "GET admin/video/delVideo/",
		"GET admin/halaman/depan/update_foto?image_no=1&id_berita=", "GET admin/halaman/depan/StatusYoutube?status=Aktif&id_youtube=",
		"POST admin/halaman/depan/UpdateYoutube?link=https://youtu.be/abc&id_youtube=", "GET admin/halaman/depan/DeleteYoutube/",
		"PATCH admin/floatingvideo/{}?judul=a", "DELETE admin/floatingvideo/", "GET home/close_Read?id_materi_submit=",
	} {
		for id, sah := range map[string]bool{"%20": false, "abc": false, "1a": false, "0": false, "7": true} {
			path := pola + id
			if strings.Contains(pola, "{}") {
				path = strings.Replace(pola, "{}", id, 1)
			}
			repo := &repoPalsu{}
			router := httpx.NewRouter()
			NewHandler(NewService(repo)).Register(router)
			method, path, _ := strings.Cut(path, " ")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(method, "/api/migrasi/"+path, nil))
			if (w.Code == 400) == sah || (repo.menulis == 1) != sah {
				t.Errorf("%s: %d, menulis %d kali", path, w.Code, repo.menulis)
			}
		}
	}
}
