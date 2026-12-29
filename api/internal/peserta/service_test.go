package peserta

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/skip2/go-qrcode"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

// fakeRepo hanya mengisi method yang dipakai uji; yang lain panic lewat interface nil.
type fakeRepo struct {
	Repository
	card, owner, cv  row.Row
	password         string
	insert, updated  map[string]any
	updatedUID, name string
}

func (f *fakeRepo) List(_ context.Context, nama string) ([]row.Row, error) {
	f.name = nama
	return nil, nil
}
func (f *fakeRepo) Update(_ context.Context, uid string, fields map[string]any) error {
	f.updatedUID, f.updated = uid, fields
	return nil
}
func (f *fakeRepo) Card(context.Context, string) (row.Row, error)      { return f.card, nil }
func (f *fakeRepo) CardOwner(context.Context, string) (row.Row, error) { return f.owner, nil }
func (f *fakeRepo) CardPasswordMatches(_ context.Context, _, password string) (bool, error) {
	return password == f.password, nil
}
func (f *fakeRepo) InsertCard(_ context.Context, fields map[string]any) error {
	f.insert = fields
	return nil
}
func (f *fakeRepo) UpdateCard(ctx context.Context, uid string, fields map[string]any) error {
	return f.Update(ctx, uid, fields)
}
func (f *fakeRepo) CV(context.Context, string) (row.Row, error) { return f.cv, nil }
func (f *fakeRepo) Certificates(context.Context, map[string]any) ([]row.Row, error) {
	return []row.Row{{"id": int64(1)}}, nil
}

func TestListNamaNolBerartiSemua(t *testing.T) {
	repo := &fakeRepo{name: "belum dipanggil"}
	if NewService(repo).List(context.Background(), "0"); repo.name != "" {
		t.Errorf("filter nama: %q", repo.name)
	}
}

func TestUpdateTidakMengosongkanPassword(t *testing.T) {
	for _, kosong := range []any{nil, ""} {
		repo := &fakeRepo{}
		err := NewService(repo).Update(context.Background(), "UID1", map[string]any{"password": kosong, "alamat": nil})
		if err != nil || !reflect.DeepEqual(repo.updated, map[string]any{"alamat": nil}) {
			t.Errorf("password %#v: kolom yang diubah %v (%v)", kosong, repo.updated, err)
		}
	}
	repo := &fakeRepo{}
	if err := NewService(repo).Update(context.Background(), "UID1", map[string]any{"password": nil}); !errors.Is(err, ErrNoFields) || repo.updated != nil {
		t.Errorf("tanpa kolom: %v, ditulis %v", err, repo.updated)
	}
}

func TestProfileMembukaCVHanyaDenganPasswordBenar(t *testing.T) {
	s := NewService(&fakeRepo{owner: row.Row{"nama": "A"}, cv: row.Row{"image": "cv.jpg"}, password: "rahasia"})
	for password, terbuka := range map[string]bool{"": false, "salah": false, "rahasia": true} {
		p, err := s.Profile(context.Background(), "UID1", password)
		_, cv := p["cv"]
		_, sertifikat := p["sertifikat"]
		if err != nil || p["user"] == nil || cv != terbuka || sertifikat != terbuka {
			t.Errorf("password %q: %v (%v)", password, p, err)
		}
	}
	if p, err := NewService(&fakeRepo{}).Profile(context.Background(), "UID1", ""); p != nil || err != nil {
		t.Errorf("peserta tanpa kartu: %v (%v)", p, err)
	}
}

func TestSaveCard(t *testing.T) {
	baru, lama := &fakeRepo{}, &fakeRepo{card: row.Row{"id": int64(1)}}
	for _, repo := range []*fakeRepo{baru, lama} {
		if _, err := NewService(repo).SaveCard(context.Background(), "UID1", map[string]any{"background": "3"}); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(baru.insert, map[string]any{"uid_peserta": "UID1", "background": "3"}) || baru.updated != nil {
		t.Errorf("kartu baru: insert %v, update %v", baru.insert, baru.updated)
	}
	if !reflect.DeepEqual(lama.updated, map[string]any{"background": "3"}) || lama.updatedUID != "UID1" || lama.insert != nil {
		t.Errorf("kartu lama: insert %v, update %v", lama.insert, lama.updated)
	}
	if _, err := NewService(baru).SaveCard(context.Background(), "", nil); !errors.Is(err, ErrNoUID) {
		t.Errorf("uid kosong: %v", err)
	}
}

func TestRenderCardMemakaiQRPesertaYangDiminta(t *testing.T) {
	dir := t.TempDir()
	biru := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for i := 0; i < len(biru.Pix); i += 4 {
		biru.Pix[i+2], biru.Pix[i+3] = 255, 255
	}
	var file bytes.Buffer
	jpeg.Encode(&file, biru, nil)
	os.WriteFile(filepath.Join(dir, "latar.jpg"), file.Bytes(), 0o600)

	for _, uid := range []string{"UID111111111111111111", "UID222222222222222222"} {
		s := &Service{Repository: &fakeRepo{card: row.Row{"uid_peserta": uid, "image": "latar.jpg"}}, cardDir: dir}
		out, err := s.RenderCard(context.Background(), uid)
		if err != nil {
			t.Fatal(err)
		}
		card, err := png.Decode(bytes.NewReader(out))
		if err != nil || card.Bounds() != image.Rect(0, 0, 2209, 1200) {
			t.Fatalf("ukuran kartu: %v (%v)", card.Bounds(), err)
		}
		if r, _, b, _ := card.At(5, 5).RGBA(); r > 0x1000 || b < 0xe000 {
			t.Errorf("latar tidak tergambar: %v", card.At(5, 5))
		}
		qr, _ := qrcode.New("https://investalearning.com/profile/"+uid[3:], qrcode.Highest)
		qr.DisableBorder = true
		want := qr.Bitmap()
		x0, y0 := (2209-4*len(want)+1)/2, (1200-4*len(want)+1)/2
		for y, line := range want {
			for x, hitam := range line {
				if hitam != (card.At(x0+4*x+1, y0+4*y+1) == color.RGBA{A: 255}) {
					t.Fatalf("%s: kotak QR %d,%d salah", uid, x, y)
				}
			}
		}
	}
}

func TestRenderCardMenolakLatarDiLuarFolder(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "rahasia.jpg"), []byte("x"), 0o600)
	os.Mkdir(filepath.Join(dir, "kartu"), 0o700)
	for _, name := range []string{"../rahasia.jpg", filepath.Join(dir, "rahasia.jpg"), "..", ".", "", "tidak-ada.jpg"} {
		s := &Service{Repository: &fakeRepo{card: row.Row{"uid_peserta": "UID1", "image": name}}, cardDir: filepath.Join(dir, "kartu")}
		if _, err := s.RenderCard(context.Background(), "UID1"); !errors.Is(err, ErrNoBackground) {
			t.Errorf("latar %q: %v", name, err)
		}
	}
	if _, err := (&Service{Repository: &fakeRepo{}}).RenderCard(context.Background(), "UID1"); !errors.Is(err, ErrNoCard) {
		t.Errorf("tanpa kartu: %v", err)
	}
}

func (f *fakeRepo) DeleteCertificates(_ context.Context, where map[string]any) (int64, error) {
	f.updated = where
	return 1, nil
}

func TestIDKosongDitolak(t *testing.T) {
	for request, code := range map[string]int{
		"DELETE home/peserta/sertifikat":                      400,
		"DELETE home/peserta/sertifikat?id=":                  400,
		"DELETE home/peserta/sertifikat?id=1a":                400,
		"DELETE home/peserta/sertifikat?uid_peserta=":         400,
		"DELETE home/peserta/sertifikat?uid_peserta=UID1&id=": 400,
		"DELETE home/peserta/sertifikat?uid_peserta=UID1":     200,
		"DELETE home/peserta/sertifikat?id=3":                 200,
		"PATCH home/peserta?uid=&nama=a":                      400,
		"POST admin/peserta/UpdatePeserta?uid=&nama=a":        400,
		"PATCH home/peserta?uid=UID1&nama=a":                  200,
	} {
		repo := &fakeRepo{}
		router := httpx.NewRouter()
		NewHandler(NewService(repo)).Register(router)
		method, path, _ := strings.Cut(request, " ")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/migrasi/"+path, nil))
		if w.Code != code || (repo.updated != nil) != (code == 200) {
			t.Errorf("%s: %d, menulis %v", request, w.Code, repo.updated)
		}
	}
}

func TestSaveCardTidakMengosongkanPassword(t *testing.T) {
	repo := &fakeRepo{card: row.Row{"id": int64(1)}}
	_, err := NewService(repo).SaveCard(context.Background(), "UID1", map[string]any{"password": "", "background": "3"})
	if _, ada := repo.updated["password"]; ada || err != nil {
		t.Errorf("%v (%v)", repo.updated, err)
	}
}

// API lama menulis 14:53 sebagai 02:53 tanpa AM/PM.
func TestSessionsJam24HanyaJikaDiminta(t *testing.T) {
	baca := func(jam24 bool) row.Row {
		rows, err := NewService(sesiRepo{}).Sessions(context.Background(), "UID1", jam24)
		if err != nil {
			t.Fatal(err)
		}
		return rows[0]
	}
	if r := baca(true); r["mulai"] != "2026-09-21 14:53:09" || r["start_time"] != "21-09-2026 02:53:09" {
		t.Errorf("jam24: %v", r)
	}
	if r := baca(false); r["mulai"] != nil {
		t.Errorf("tanpa jam24 bentuknya harus sama dengan API lama: %v", r)
	}
}

type sesiRepo struct{ Repository }

func (sesiRepo) Sessions(context.Context, string) ([]row.Row, error) {
	return []row.Row{{"start_time": "2026-09-21 14:53:09", "end_time": nil}}, nil
}
