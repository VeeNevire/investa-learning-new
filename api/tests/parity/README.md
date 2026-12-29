# Uji kesetaraan dengan API lama

Mengirim request yang sama ke API lama (AdonisJS) dan API Go, lalu membandingkan status HTTP, JSON,
dan baris database yang berubah. Butuh container `investalearning-dev-db`, `node`, dan folder
`../../../backend/api-investalearning`. Email dari API lama dialihkan ke memori dan koneksi keluarnya
diblokir (`stub.js`). Email API Go ditampung server SMTP di 127.0.0.1 (`mailbox.go`).

```bash
export PARITY_DUMP_DIR=/folder/berisi/inti.sql/dan/kecil.sql   # hanya untuk pengisian pertama
go run ./tests/parity -module auth                    # semua kasus di cases/auth.json
go run ./tests/parity -module auth -run 'login_api'   # hanya nama yang cocok dengan regex
go run ./tests/parity -module auth -old-only          # lihat respons API lama saat menulis kasus
go run ./tests/parity -module auth -reset             # isi ulang old_auth dan new_auth
go run ./tests/parity -module auth -ref               # kecepatan pada data penuh, hanya baca
```

Kasus yang macet lebih dari 3 menit menghentikan runner dengan nama kasusnya. Isi ulang tidak perlu: run berikutnya memulihkan data.

Exit code: 0 lulus semua, 1 ada yang gagal, 2 runner tidak bisa jalan.

## Menulis kasus

Satu file per modul: `cases/<modul>.json`, berisi array.

```json
{
  "name": "login_api berhasil",
  "method": "POST",
  "path": "/api/migrasi/login/login_api",
  "vars": {"u,p": "SELECT userid, password FROM peserta WHERE statusaktif='YES' ORDER BY uid LIMIT 1"},
  "form": {"username": "${u}", "password": "${p}", "ip": "127.0.0.1"},
  "tables": {"waktu": []}
}
```

**Jangan menulis data asli** (nama, email, username, password) di file kasus. Ambil lewat `vars`,
dan selalu pakai `ORDER BY` supaya hasilnya tetap.

| Key | Isi |
|---|---|
| `name`, `path` | Wajib. `${x}` di `path` otomatis di-escape. |
| `method` | Bawaan `GET`. |
| `setup` | Daftar SQL yang dijalankan di kedua database sebelum request, untuk tabel yang kosong di data uji. |
| `vars` | Nama ke SQL. `"u,p"` mengisi dua variabel dari satu baris. Dipakai sebagai `${u}` di path, query, form, json, raw, dan headers. |
| `query`, `form`, `json`, `raw` | Isi request. Pilih satu dari `form`, `json`, `raw`. Array di `form` dikirim sebagai key berulang. |
| `headers` | Header request tambahan. |
| `ignore` | Path yang dilewati: `data.*.id`. `*` cocok dengan satu bagian, `$` seluruh body, `Content-Type` tipe respons. |
| `removed` | Path yang ada di API lama dan wajib hilang di Go: `data.password`. Gagal juga jika di API lama tidak ada, supaya salah ketik ketahuan. |
| `unordered` | Path array yang urutannya acak (`ORDER BY RAND()`): `data`. |
| `check_headers` | Header respons yang ikut dibandingkan. |
| `tables` | Tabel yang harus berubah, dengan kolom yang diabaikan: `{"waktu": ["ip"]}`. |
| `differs` | Perbedaan yang disengaja, lihat di bawah. |
| `save`, `keep` | Untuk alur beberapa langkah, lihat di bawah. |

Key yang salah ketik ditolak.

## Yang dianggap sama

- Urutan key JSON; key yang hilang dan `null`; `1` dan `1.0`. Tetapi `1` dan `"1"` berbeda, begitu juga `[]` dan `null`.
- Dua waktu dengan bentuk yang sama yang selisihnya di bawah 30 detik.
- Isi galat bawaan Adonis (`{"name", "message", "code", "status"}`): hanya status HTTP yang dibandingkan.

## Database

Tabel yang ditulis request terdeteksi sendiri, termasuk oleh `GET` dan termasuk yang tidak disebut di `tables`.
Baris yang berubah di `old_<modul>` dan `new_<modul>` dibandingkan, lalu isinya dikembalikan seperti semula.
Jadi tiap kasus mulai dari data yang sama, dan urutan atau pengulangan kasus tidak berpengaruh.

## Perbedaan yang disengaja

```json
"differs": {
  "reason": "Input wajib yang tidak dikirim sekarang ditolak dengan 400",
  "status": 400,
  "body": {"status": 400, "message": "Input username wajib dikirim"},
  "writes": {"waktu": 0}
}
```

Respons Go dibandingkan dengan `status` dan `body` ini, bukan dengan API lama. `writes` hanya untuk tabel yang
penulisannya juga sengaja berbeda: jumlah baris yang boleh berubah di Go. Tabel lain tetap dibandingkan.

## Alur beberapa langkah

`keep` membiarkan perubahan database untuk kasus berikutnya. `save` menyimpan nilai dari respons
masing-masing API menjadi variabel. Nilai yang tidak lagi dikirim API Go (token reset) diambil dari tautan di emailnya.

```json
{"name": "reset 1 minta tautan", "...": "...", "save": {"kunci": "data.key", "tok": "data.verification"}},
{"name": "reset 2 ganti password", "form": {"key": "${kunci}", "verification": "${tok}", "password": "baru"}}
```

Beri awalan nama yang sama supaya `-run` menjalankan semuanya.
