# api-investalearning-go

Penulisan ulang API Investalearning dari AdonisJS ke Go: `net/http`, GORM, MySQL yang sama,
URL dan bentuk respons yang sama. Daftar route ada di [ROUTES.md](ROUTES.md).

## Menjalankan

```bash
cp .env.example .env   # isi APP_KEY, DB_USER, DB_PASSWORD
go run ./cmd/api
curl http://127.0.0.1:3334/health
```

## Struktur

```
cmd/api/              merakit semua modul dan menjalankan server
internal/
  auth, admin, ...    satu folder per modul:
    handler.go        baca request, panggil service, tulis JSON
    service.go        aturan bisnis dan interface Repository
    repository.go     semua query modul (GORM)
  model/              struct GORM, satu per tabel, dipakai bersama semua modul
  database/           koneksi, Rows, First, Paginate, Insert
  row/                hasil query dengan bentuk JSON seperti API lama
  httpx/              router, baca input, tulis JSON
  moment/             format tanggal seperti moment.js
  middleware/         log, CORS, API key
  config/             environment dan .env
tests/parity/         membandingkan API ini dengan API lama
```

## Contoh satu endpoint

```go
// handler.go
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/slider/slide/{page}", h.list)
	r.Handle("POST /api/migrasi/admin/slider/updatestatus", h.updateStatus)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := h.svc.ListSlider(r.Context(), httpx.ParamInt(r, "page"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, page)
}

// service.go: ListSlider tidak punya aturan, jadi cukup ada di interface.
// Service menanam Repository, sehingga h.svc.ListSlider langsung sampai ke sana.
type Repository interface {
	ListSlider(ctx context.Context, page int) (row.Page, error)
}

// repository.go
func (r *MySQLRepository) ListSlider(ctx context.Context, page int) (row.Page, error) {
	q := r.db.WithContext(ctx).Model(&model.TImageSlide{}).Order("id DESC")
	return database.Paginate(q, page, 10)
}
```

## Aturan

**Lapisan**
- Service tidak mengimpor `net/http`, `httpx`, atau `gorm`. GORM hanya ada di `repository.go`.
- Service hanya menulis method yang punya aturan. Yang tidak punya cukup dideklarasikan di `Repository`.
- Modul besar boleh dipecah per fitur: `handler_slider.go`, `repository_slider.go`.

**Query**
- Nilai dari klien selalu lewat `?`, tidak pernah digabung ke teks SQL. Nama tabel, kolom, atau arah urut
  dari klien harus dicocokkan ke daftar yang diizinkan.
- Data untuk respons dibaca dengan `database.Rows`, `First`, atau `Paginate`. Join dan laporan boleh memakai `db.Raw`.
- Data untuk logika dibaca ke struct `model` dengan `Take` (`First` milik GORM menambah ORDER BY).
- INSERT lewat `database.Insert(db.Model(&model.X{}), map)`, UPDATE lewat `Updates(map[string]any{...})`.
  Jangan `Updates` dengan struct: nilai kosong dan 0 akan dilewati.
- Jangan pakai `AutoMigrate`. Perubahan skema lewat file SQL.
- Menulis lebih dari satu tabel harus di dalam `db.Transaction`.

**Input**
- `httpx.ReadInput` membedakan kunci yang tidak dikirim (tidak ada di map) dan yang dikirim kosong (`nil`).
  `Pick` menjaga perbedaan itu untuk INSERT dan UPDATE.

**Kontrak**
- URL, nama key, dan status HTTP sama dengan API lama, termasuk `status` di dalam body.
- Perbedaan yang disengaja:
  - Password dan hash password tidak pernah dikirim.
  - Kunci jawaban dan solusi tidak dikirim selama tryout berjalan.
  - Input wajib yang tidak dikirim menghasilkan 400. Di API lama hasilnya 500.
  - Rincian error database tidak dikirim ke klien.
  - `GET admin/hasil/ujian/tampil/:page` menerima saringan opsional `q`, `jenis_ujian`, `kelas`, dan `urut` (misalnya `nama` atau `-nama`).
  - `DELETE admin/bank/soal/delete/:id` menolak soal yang sudah dipakai dengan 409. `GET` tetap menghapus tanpa syarat.
  - `GET admin/peserta/LogPeserta/:uid?jam24=1` menambahkan `mulai` dengan jam 24 di setiap baris.
