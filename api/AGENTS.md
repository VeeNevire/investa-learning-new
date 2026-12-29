# Panduan untuk Codex

Proyek ini menulis ulang API AdonisJS `../../../backend/api-investalearning` ke Go. Baca `README.md` dulu
(struktur, contoh endpoint, aturan), lalu tabel modul Anda di `ROUTES.md`.

## Pembagian tugas

| Modul | Route | Pengerja | Status |
|---|---|---|---|
| peserta, ujian, laporan, sertifikat, konten | 174 | Claude | sudah ditulis, lulus uji paritas |
| auth, admin, banksoal | 53 | Claude | sudah ditulis, lulus uji paritas |
| vidcon | 15 | Claude | sudah ditulis, lulus uji paritas |
| berita | 60 | Codex | sudah ditulis, lulus uji paritas |
| langganan | 21 | Codex | sudah ditulis, lulus uji paritas |

Semua 323 route sudah ditulis. Hasil uji paritas dan 3 perbedaan kecil yang tersisa: `tests/parity/HASIL.md`.

## Batas

- Ubah hanya folder modul yang ditugaskan pemilik. Claude bekerja bersamaan di folder proyek yang sama.
- Jangan ubah paket bersama (`httpx`, `database`, `row`, `moment`, `model`, `mail`, `middleware`, `config`),
  `cmd/api/main.go`, `README.md`, `ROUTES.md`, atau `tests/parity/`. Modul Anda sudah dirakit di `main.go`.
  Jika ada yang kurang di sana, buat pembantu kecil di modul Anda dan laporkan.
- Proyek lama `../../../backend/api-investalearning` hanya untuk dibaca. Jangan buka `.env` atau `.env.save` di sana.
- Jangan menyambung ke MySQL port 3306: itu data asli pemilik.
- Jangan menulis data pribadi ke repo, mengirim email sungguhan, `git init`, atau commit.
- Jangan menambah dependency atau menaikkan versi Go di `go.mod` (1.22).

## Pola modul

- `handler.go`, `service.go`, `repository.go` wajib ada. Kerangkanya sudah tersedia, tinggal diisi.
- `net/http` untuk handler, GORM untuk database, dan GORM hanya di `repository.go`.
- Contoh yang sudah jadi: `internal/peserta/`.

## Perilaku API lama yang harus ditiru

1. URL, nama key, dan status HTTP sama persis.
2. `request.only([...])` membaca query string dan body. Kunci tidak dikirim berarti kolomnya dilewati;
   string kosong menjadi `null`. Pakai `httpx.ReadInput`, `Pick`, `Require`.
3. `.first()` tanpa hasil: key-nya hilang dari JSON.
4. `Database.raw()` mengembalikan `[rows, fields]`, jadi `hasil[0]` adalah barisnya.
5. `paginate` = `database.Paginate`. Kolom agregat tanpa alias tetap memakai nama aslinya, misalnya `count(*)`.
6. UPDATE dan DELETE mengembalikan jumlah baris. INSERT mengembalikan `[id]`.
7. Array kosong = `[]`, bukan `null`.
8. moment: waktu lokal WIB, `hh` = jam 12-an, `D` tanpa nol di depan.
9. Parameter opsional `:x?` didaftarkan sebagai dua pola.
10. Controller tanpa `return` menjawab 204: `httpx.NoContent(w)`.
11. Route GET yang mengubah data tetap GET.

## Perbedaan yang memang diminta

- Nilai dari klien selalu lewat `?`, tidak pernah digabung ke teks SQL.
- Password, hash, `verification`, dan token tidak pernah dikirim, termasuk lewat `SELECT *`.
- UPDATE dan DELETE tanpa kunci (`id`, `uid`) dijawab 400. Di kode lama sebagian mengenai seluruh tabel.
- `NOT IN` dengan daftar kosong: hilangkan syaratnya.
- Menulis lebih dari satu tabel harus di dalam `db.Transaction`.
- Bug lama boleh dibetulkan hanya jika niat kodenya jelas dan hasil lamanya salah atau selalu gagal. Laporkan.

## Catatan khusus vidcon

Sumber: `app/Controllers/Http/Admin/VidconController.js` dan `Home/LiveVideo.js` di proyek lama.

- `TampilJadwal` dipakai web baru. `data[]` wajib berisi `id_vidcon,title,total_peserta,status,jadwal,namag,code`.
  Tetap satu baris per peserta, dan jadwal tanpa peserta tetap tidak tampil.
- Format `jadwal`: `Wednesday, March 24, 2021 12:00 AM`.
- `Get_Guru`: hapus `passg`. `list_peserta`: hapus `password` dan `verification` di `data` dan `peserta`.
- `live/now`, `live/recent`, `live/scheduled` menulis waktu `12/3/2026 9:5:7` tanpa nol di depan,
  urutannya bulan/tanggal/tahun: pakai `fmt.Sprintf`.
- `live/now` mengirim ID video saja (17 huruf awal `link` dibuang). Route `live` lain mengirim link penuh.
- `GET live?page=` di API lama selalu 500 karena fungsi `.page` tidak ada. Betulkan
  menjadi `OFFSET (page-1)*limit`; `data` tetap array biasa.
- `edit_vidcon` memberi jam 12-an tanpa AM/PM, sehingga jadwal sore menjadi pagi saat disimpan ulang.
  Pertahankan dulu dan laporkan.
- `vidcon.id_kelas` menunjuk `m_kelas.id`, bukan `I/II/III`.

## Selesai berarti

- Semua route modul di `ROUTES.md` terdaftar.
- `gofmt -l internal/vidcon` tidak mengeluarkan apa pun; `go vet ./internal/vidcon/` dan
  `go test ./internal/vidcon/` lulus.
- Aturan yang rawan (format tanggal, kunci kosong) punya unit test kecil di `service_test.go`.
- Laporan singkat dalam bahasa Indonesia: route selesai x dari y, perbedaan yang disengaja, dan bagian yang meragukan.
  Tulis bahwa kesamaan dengan API lama belum diuji.
