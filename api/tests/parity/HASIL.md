# Hasil uji paritas

Disusun dari run terakhir tiap modul. Route dihitung teruji jika API lama menjawab dengan data atau mengubah tabel.

| Modul | Route teruji | Kasus | Lulus | Gagal |
|---|---:|---:|---:|---:|
| ujian | 10/10 | 53 | 53 | 0 |
| auth | 8/8 | 56 | 56 | 0 |
| laporan | 22/23 | 42 | 40 | 2 |
| langganan | 21/21 | 33 | 33 | 0 |
| berita | 60/60 | 80 | 79 | 1 |
| admin | 14/14 | 26 | 26 | 0 |
| peserta | 20/21 | 62 | 62 | 0 |
| banksoal | 31/31 | 50 | 50 | 0 |
| vidcon | 15/15 | 22 | 22 | 0 |
| sertifikat | 36/37 | 80 | 80 | 0 |
| konten | 82/83 | 108 | 108 | 0 |
| Total | 319/323 | 612 | 609 | 3 |

## Bug

Tidak ada bug tinggi atau sedang. Tiga perbedaan rendah belum punya dasar tertulis, jadi kasusnya dibiarkan GAGAL:

| Route | Kasus | API lama | API Go | Lokasi |
|---|---|---|---|---|
| `GET report/AnalisaRata/:id` | `AnalisaRata` | 500, fungsinya tidak ada | 501 | `internal/laporan/handler.go:78` |
| `GET admin/berita/edit_transaksi2/:id` | `edit_transaksi2 tidak ada` | 500 | 200 tanpa body | `internal/berita/handler.go:158` |
| `GET admin/hasil/ujian/detail/:id` | `hasil ujian detail: elemen kedua soal ...` | `soal[1]` berisi keterangan kolom driver MySQL | `soal[1]` = `[]` | `internal/laporan/handler.go`, `detailHasilUjian` |

Pertanyaan untuk pemilik, bukan bug:

- `PATCH home/peserta/card` dengan password kosong kini 400, sesuai aturan "password kosong = tidak diubah". Akibatnya password kartu tidak bisa dihapus lagi.
- Kunci di `POST admin/hasil/ujian/tryout/detail` kosong selama ada satu peserta yang belum selesai. Di data uji, 80 dari 139 percobaan paket punya tryout yang tidak pernah diselesaikan, jadi kuncinya tetap kosong selama tryout itu terbuka.
- Satu peserta lahir tahun 0091: API lama mengirim 1991, API Go mengirim tahun aslinya. Barisnya diabaikan di `ListPeserta` dan `list_peserta`.

## Cakupan data

- `ujian_detail` di data uji hanya berisi ujian U11087 ke atas. Kasus laporan memilih ujian di rentang itu, supaya perbandingannya tidak sama-sama kosong.
- Perbedaan yang disengaja tercatat di `differs`, atau di `ignore` dengan alasan di nama kasus. Urutan yang tidak ditentukan API lama memakai `unordered`.
- Nilai per topik `report/mobile/analis/ujian` (di API lama selalu 0) dicocokkan terpisah dengan SQL: 136 nilai dari 40 paket peserta, semua cocok.

## 10 nilai tryout yang berbeda

Data lama, bukan rumus Go. Dari 1.103 tryout selesai yang punya jawaban, 10 nilai tersimpan lebih kecil 1 sampai 3 dari hitungan ulang; sisanya sama.
Kunci soalnya tidak berubah: 440 jawaban benar di 10 ujian itu juga dihitung benar di ujian peserta lain yang nilainya cocok.
Yang paling mungkin, jawaban itu tersimpan sesudah nilai dihitung. API lama mengizinkannya, API Go menolaknya dengan 409.

## Alat uji macet

Tidak terulang dalam 9 run `ujian`, jadi penyebabnya belum terbukti. Dugaan:

- API lama menyimpan soal ujian satu per satu (sampai 491 INSERT), masing-masing menunggu disk. Kasus itu memakan 7 sampai 10 detik saat disk lancar. Run yang dulu terputus berhenti tepat di kasus ini.
- `rep.sh` menaruh `flock` di luar `timeout`, jadi menunggu kunci tidak ada batasnya.

Sekarang kasus yang lebih dari 3 menit menghentikan runner dengan nama kasusnya. Toleransi waktu naik dari 10 ke 30 detik.

## Route belum teruji dengan data

- `GET /api/migrasi/report/AnalisaRata/:id` (laporan): fungsinya tidak ada di API lama, selalu 500
- `GET /api/migrasi/home/peserta/card/generate` (peserta): file latar kartu tidak ada di server uji; hanya jalur gagalnya yang sama (500)
- `GET /api/migrasi/admin/sertifikat/list2` (sertifikat): selalu 500 di kedua API, kolom sertifikat2.uid_peserta tidak ada
- `GET /api/migrasi/home/question` (konten): selalu 500 di kedua API, tabel question tidak ada
