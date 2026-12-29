# Catatan engineer untuk QA: auth, admin, banksoal

Ketiga modul belum pernah dijalankan lewat uji banding.

- `cases/auth.json` perlu disesuaikan. `reset-password` kini hanya mengirim `data.key`, jadi alur yang mengambil
  token dari respons akan gagal. `data.verification` dan `link` masuk `removed`, begitu juga
  `data.verification` di `login_berita_api`.
- admin dan banksoal belum punya file kasus.
- Password kini peka huruf besar-kecil. Klien yang mengirim MD5 huruf besar akan gagal masuk.
- `EditPelajaran`, `EditSoal`, dan route `...Id/:id` tanpa hasil menjawab 200 tanpa body. Ini simpulan dari
  simulasi, belum dicocokkan dengan server lama.
- Urutan baris bisa berbeda di `SumHasil`, `MateritopikDetail`, `detailAdmin`, `DataSoal`, `allSoal`: pakai `unordered`.
- `StoreAdmin` tetap 204 untuk akun baru dan untuk ganti username tanpa password.
- `data/soal/DeleteSoal` baru dicoba pada paket kosong. Uji dengan paket berisi.
- Email reset gagal terkirim = 500. `MAIL_HOST` kosong = jawaban sukses tanpa email.
- TLS langsung port 465 belum diuji.

## Perbedaan disengaja dari perbaikan 18 temuan QA

- ID kosong, 0, atau bukan angka di route tambah, ubah, dan hapus menjawab 400.
- `storejawaban` pada ujian SELESAI menjawab 409 (mobile: HTTP 200 dengan `response: 409`). `hitungHasil` kedua tidak menghitung ulang.
- `kunci` di laporan tryout admin bernilai null selama tryout itu belum SELESAI.
- `verification` tidak lagi dikirim di data peserta.
- `DeleteSoal`, `tambahSoal`, `HapusSoal`: `table` selain `latihan` dan `tryout` menjawab 400.
- Order tanpa invoice mendapat kode `PB...`, bukan `INV-`. Bukti atau harga kosong menjawab 400, invoice tak dikenal 404.
- Balasan komentar ke induk dari berita lain menjawab 400.
- Vidcon: `list_peserta` tanpa `verification`, dan `live?page=` memakai OFFSET yang benar (lama: 500).

`cmd/api/integrasi_test.go` menguji ini ke salinan database lengkap lewat `TEST_SALINAN_DB`. Jangan arahkan ke data asli.
