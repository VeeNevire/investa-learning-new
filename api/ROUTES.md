# Route lama per modul

Semua route di bawah belum dipindahkan ke Go.

## auth (8)

Login, registrasi, logout, reset password.

| Method | URL | Handler lama |
|---|---|---|
| POST | `/api/migrasi/login/registrasi` | `Home/LoginController.Registrasi` |
| POST | `/api/migrasi/login/login_api` | `Home/LoginController.login_api` |
| POST | `/api/migrasi/login/logOut` | `Home/LoginController.logOut` |
| POST | `/api/migrasi/login/registrasi_berita` | `Home/LoginController.registrasi_berita` |
| GET | `/api/migrasi/login/get_paket` | `Home/LoginController.get_paket` |
| POST | `/api/migrasi/login/login_berita_api` | `Home/LoginController.login_berita_api` |
| POST | `/api/migrasi/login/reset-password` | `Home/LoginController.resetPasswordRequest` |
| POST | `/api/migrasi/login/change-password` | `Home/LoginController.changePassword` |

## admin (14)

Akun admin dan koordinator.

| Method | URL | Handler lama |
|---|---|---|
| POST | `/api/migrasi/admin/login` | `Admin/AdminController.login` |
| GET | `/api/migrasi/admin/listAdmin/:page` | `Admin/AdminController.listAdmin` |
| GET | `/api/migrasi/admin/detailAdmin` | `Admin/AdminController.detailAdmin` |
| GET | `/api/migrasi/admin/lastCode` | `Admin/AdminController.lastCode` |
| POST | `/api/migrasi/admin/updateStatus` | `Admin/AdminController.updateStatus` |
| POST | `/api/migrasi/admin/StoreAdmin` | `Admin/AdminController.StoreAdmin` |
| GET | `/api/migrasi/admin/DeleteAdmin/:id` | `Admin/AdminController.DeleteAdmin` |
| GET | `/api/migrasi/admin/Store-guru/:id/:idg` | `Admin/AdminController.Storeguru` |
| GET | `/api/migrasi/admin/Del-Detail-Peserta/:id/:idg` | `Admin/AdminController.Deldetailpeserta` |
| GET | `/api/migrasi/admin/filter` | `Admin/AdminController.filter` |
| GET | `/api/migrasi/home/koor/MateriTopik/:id` | `Home/KoorController.MateriTopik` |
| GET | `/api/migrasi/home/koor/SumHasil/:id` | `Home/KoorController.SumHasil` |
| GET | `/api/migrasi/home/koor/vidcon` | `Home/KoorController.vidcon` |
| GET | `/api/migrasi/home/koor/MateritopikDetail/:id` | `Home/KoorController.MateritopikDetail` |

## peserta (21)

Data, profil, dan kartu peserta.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/admin/peserta/ListPeserta` | `Admin/PesertaController.ListPeserta` |
| GET | `/api/migrasi/admin/peserta/DetailPeserta/:id` | `Admin/PesertaController.DetailPeserta` |
| POST | `/api/migrasi/admin/peserta/UpdatePeserta` | `Admin/PesertaController.UpdatePeserta` |
| GET | `/api/migrasi/admin/peserta/DeletePeserta/:id` | `Admin/PesertaController.DeletePeserta` |
| GET | `/api/migrasi/admin/peserta/UpdateStatus/:status/:uid` | `Admin/PesertaController.UpdateStatus` |
| GET | `/api/migrasi/admin/peserta/LogPeserta/:uid` | `Admin/PesertaController.LogPeserta` |
| GET | `/api/migrasi/admin/peserta/background` | `Admin/PesertaController.getCardBackground` |
| POST | `/api/migrasi/home/peserta` | `Home/PesertaController.getDataUser` |
| PATCH | `/api/migrasi/home/peserta` | `Home/PesertaController.updateProfile` |
| POST | `/api/migrasi/home/peserta/profile` | `Home/PesertaController.getUserProfile` |
| GET | `/api/migrasi/home/peserta/card` | `Home/PesertaController.getCard` |
| POST | `/api/migrasi/home/peserta/card` | `Home/PesertaController.saveOrUpdateCard` |
| PATCH | `/api/migrasi/home/peserta/card` | `Home/PesertaController.saveOrUpdateCard` |
| GET | `/api/migrasi/home/peserta/card/generate` | `Home/PesertaController.renderCard` |
| GET | `/api/migrasi/home/peserta/background` | `Home/PesertaController.getCardBackground` |
| POST | `/api/migrasi/home/peserta/background` | `Home/PesertaController.insertOrUpdateBackground` |
| GET | `/api/migrasi/home/peserta/cv/:uid_peserta` | `Home/PesertaController.getCV` |
| POST | `/api/migrasi/home/peserta/cv` | `Home/PesertaController.insertOrUpdateCV` |
| GET | `/api/migrasi/home/peserta/sertifikat` | `Home/PesertaController.getSertifikat` |
| POST | `/api/migrasi/home/peserta/sertifikat` | `Home/PesertaController.insertOrUpdateSertifikat` |
| DELETE | `/api/migrasi/home/peserta/sertifikat` | `Home/PesertaController.deleteSertifikat` |

## banksoal (31)

Bank soal, paket soal, pelajaran.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/admin/pelajaran/ListPelajaran/:page` | `Admin/PelajaranController.ListPelajaran` |
| POST | `/api/migrasi/admin/pelajaran/UpdateStatus` | `Admin/PelajaranController.UpdateStatus` |
| GET | `/api/migrasi/admin/pelajaran/EditPelajaran/:id` | `Admin/PelajaranController.EditPelajaran` |
| GET | `/api/migrasi/admin/pelajaran/lastCode` | `Admin/PelajaranController.lastCode` |
| POST | `/api/migrasi/admin/pelajaran/StorePelajaran` | `Admin/PelajaranController.StorePelajaran` |
| POST | `/api/migrasi/admin/pelajaran/UpdatePelajaran` | `Admin/PelajaranController.UpdatePelajaran` |
| GET | `/api/migrasi/admin/pelajaran/detail/ListDetail/:table` | `Admin/PelajaranDetailController.ListDetail` |
| GET | `/api/migrasi/admin/pelajaran/detail/MateriPelajaran` | `Admin/PelajaranDetailController.MateriPelajaran` |
| GET | `/api/migrasi/admin/pelajaran/detail/JenisUjian` | `Admin/PelajaranDetailController.JenisUjian` |
| GET | `/api/migrasi/admin/pelajaran/detail/Kelas` | `Admin/PelajaranDetailController.Kelas` |
| POST | `/api/migrasi/admin/pelajaran/detail/SoalLatihan/:page` | `Admin/PelajaranDetailController.SoalLatihan` |
| POST | `/api/migrasi/admin/pelajaran/detail/SoalLatihanExport` | `Admin/PelajaranDetailController.SoalLatihanExport` |
| POST | `/api/migrasi/admin/pelajaran/detail/DeleteSoalLatihan` | `Admin/PelajaranDetailController.DeleteSoalLatihan` |
| POST | `/api/migrasi/admin/pelajaran/detail/DetailTambahSoal` | `Admin/PelajaranDetailController.DetailTambahSoal` |
| GET | `/api/migrasi/admin/bank/soal/MataPelajaran` | `Admin/BanksoalController.MataPelajaran` |
| POST | `/api/migrasi/admin/bank/soal/ListSoal/:page` | `Admin/BanksoalController.ListSoal` |
| POST | `/api/migrasi/admin/bank/soal/StoreSoal` | `Admin/BanksoalController.StoreSoal` |
| GET | `/api/migrasi/admin/bank/soal/EditSoal/:id` | `Admin/BanksoalController.EditSoal` |
| GET | `/api/migrasi/admin/bank/soal/delete/:id` | `Admin/BanksoalController.DeleteSoal` |
| POST | `/api/migrasi/admin/bank/soal/UpdateSoal` | `Admin/BanksoalController.UpdateSoal` |
| GET | `/api/migrasi/admin/data/soal/MateriPelajaran` | `Admin/DataSoalController.MateriPelajaran` |
| GET | `/api/migrasi/admin/data/soal/MateriPelajaranId/:id` | `Admin/DataSoalController.MateriPelajaranId` |
| GET | `/api/migrasi/admin/data/soal/JenisUjian` | `Admin/DataSoalController.JenisUjian` |
| GET | `/api/migrasi/admin/data/soal/JenisUjianId/:id` | `Admin/DataSoalController.JenisUjianId` |
| GET | `/api/migrasi/admin/data/soal/Kelas` | `Admin/DataSoalController.Kelas` |
| GET | `/api/migrasi/admin/data/soal/kelasId/:id` | `Admin/DataSoalController.KelasId` |
| POST | `/api/migrasi/admin/data/soal/DataSoal` | `Admin/DataSoalController.DataSoal` |
| GET | `/api/migrasi/admin/data/soal/HapusSoal/:table/:kd` | `Admin/DataSoalController.HapusSoal` |
| POST | `/api/migrasi/admin/data/soal/allSoal` | `Admin/DataSoalController.allSoal` |
| POST | `/api/migrasi/admin/data/soal/DeleteSoal` | `Admin/DataSoalController.DeleteSoal` |
| POST | `/api/migrasi/admin/data/soal/tambahSoal` | `Admin/DataSoalController.tambahSoal` |

## ujian (10)

Latihan dan tryout, web dan mobile.

| Method | URL | Handler lama |
|---|---|---|
| POST | `/api/migrasi/home/latihan/CekLatihan` | `Home/LatihanController.CekLatihan` |
| POST | `/api/migrasi/home/latihan/DataSoalLatihan` | `Home/LatihanController.DataSoalLatihan` |
| POST | `/api/migrasi/home/latihan/storejawaban` | `Home/LatihanController.storejawaban` |
| POST | `/api/migrasi/home/latihan/hitungHasil` | `Home/LatihanController.hitungHasil` |
| GET | `/api/migrasi/home/latihan/list_link` | `Home/LatihanController.list_link` |
| GET | `/api/migrasi/home/latihan/update_vidcon` | `Home/LatihanController.update_vidcon` |
| POST | `/api/migrasi/home/latihan/mobile/CekLatihan` | `Home/LatihanMobileController.CekLatihan` |
| POST | `/api/migrasi/home/latihan/mobile/DataSoalLatihan` | `Home/LatihanMobileController.DataSoalLatihan` |
| POST | `/api/migrasi/home/latihan/mobile/storejawaban` | `Home/LatihanMobileController.storejawaban` |
| POST | `/api/migrasi/home/latihan/mobile/hitungHasil` | `Home/LatihanMobileController.hitungHasil` |

## laporan (23)

Hasil ujian, analisa, statistik.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/report/HasilUjian/:id` | `Home/ReportController.HasilUjian` |
| GET | `/api/migrasi/report/HasilUjianMobile/:id/:page` | `Home/ReportController.HasilUjianMobile` |
| GET | `/api/migrasi/report/AnalisaHasil/:id` | `Home/ReportController.AnalisaHasil` |
| GET | `/api/migrasi/report/AnalisaRata/:id` | `Home/ReportController.AnalisaRata` |
| GET | `/api/migrasi/report/HasilUjianKoor/:id` | `Home/ReportController.HasilUjianKoor` |
| GET | `/api/migrasi/report/SiswaAnalis/:id` | `Home/ReportController.SiswaAnalis` |
| GET | `/api/migrasi/report/summary_all/:id` | `Home/ReportController.summary_all` |
| GET | `/api/migrasi/report/peserta_summary_all/:id` | `Home/ReportController.peserta_summary_all` |
| GET | `/api/migrasi/report/SummaryPertryout` | `Home/ReportController.SummaryPertryout` |
| GET | `/api/migrasi/report/Pel_SummaryPertryout/:id` | `Home/ReportController.Pel_SummaryPertryout` |
| GET | `/api/migrasi/report/mobile/analis/jenis-ujian` | `Home/ReportController.MobileAnalisJenisUjian` |
| GET | `/api/migrasi/report/mobile/analis/ujian` | `Home/ReportController.MobileAnalisUjian` |
| GET | `/api/migrasi/admin/hasil/ujian/tampil/:page` | `Admin/HasilUjianController.TampilHasilUjian` |
| GET | `/api/migrasi/admin/hasil/ujian/detail/:id` | `Admin/HasilUjianController.DetailHasilUjian` |
| GET | `/api/migrasi/admin/hasil/ujian/tryout/tampil/:id` | `Admin/HasilTryOutController.TampilHasilTryOut` |
| POST | `/api/migrasi/admin/hasil/ujian/tryout/detail` | `Admin/HasilTryOutController.DetailHasilTryOut` |
| GET | `/api/migrasi/admin/statistic/list` | `Admin/StatisticController.list` |
| GET | `/api/migrasi/admin/statistic/monthly/:year/:month` | `Admin/StatisticController.monthly` |
| GET | `/api/migrasi/admin/statistic/date/:date` | `Admin/StatisticController.date` |
| GET | `/api/migrasi/admin/statistic/viewer_list` | `Admin/StatisticController.viewer_list` |
| GET | `/api/migrasi/admin/statistic/viewer_monthly/:year/:month` | `Admin/StatisticController.viewer_monthly` |
| GET | `/api/migrasi/admin/statistic/viewer_date/:date` | `Admin/StatisticController.viewer_date` |
| GET | `/api/migrasi/admin/statistic/viewer_detail/:category` | `Admin/StatisticController.viewer_detail` |

## sertifikat (37)

Sertifikat, logo, tanda tangan, background.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/admin/sertifikat/index` | `Home/SertifikatController.index` |
| GET | `/api/migrasi/admin/sertifikat/list` | `Admin/SertifikatController.list` |
| GET | `/api/migrasi/admin/sertifikat/list2` | `Admin/SertifikatController.list2` |
| GET | `/api/migrasi/admin/sertifikat/koordinator` | `Admin/SertifikatController.getKoordinator` |
| GET | `/api/migrasi/admin/sertifikat/peserta/:idg/:id_template?` | `Admin/SertifikatController.getPesertaKoordinator` |
| GET | `/api/migrasi/admin/sertifikat/list_peserta` | `Admin/SertifikatController.list_peserta` |
| GET | `/api/migrasi/admin/sertifikat/list_pelajaran` | `Admin/SertifikatController.list_pelajaran` |
| POST | `/api/migrasi/admin/sertifikat/store` | `Admin/SertifikatController.store` |
| GET | `/api/migrasi/admin/sertifikat/edit_sertifikat` | `Admin/SertifikatController.edit_sertifikat` |
| POST | `/api/migrasi/admin/sertifikat/store_update` | `Admin/SertifikatController.store_update` |
| DELETE | `/api/migrasi/admin/sertifikat/delete` | `Admin/SertifikatController.delete` |
| GET | `/api/migrasi/admin/sertifikat/template` | `Admin/SertifikatController.getTemplate` |
| GET | `/api/migrasi/admin/sertifikat/template/:id/:action?` | `Admin/SertifikatController.getTemplateById` |
| POST | `/api/migrasi/admin/sertifikat/template` | `Admin/SertifikatController.saveTemplate` |
| POST | `/api/migrasi/home/sertifikat/to/professionaldocs` | `Home/SertifikatController.insert_to_professionaldocs` |
| GET | `/api/migrasi/admin/sertifikat2/list2` | `Admin/SertifikatController2.list2` |
| POST | `/api/migrasi/admin/sertifikat2/store` | `Admin/SertifikatController2.store` |
| GET | `/api/migrasi/admin/sertifikat2/edit_sertifikat` | `Admin/SertifikatController2.edit_sertifikat` |
| POST | `/api/migrasi/admin/sertifikat2/store_update` | `Admin/SertifikatController2.store_update` |
| DELETE | `/api/migrasi/admin/sertifikat2/delete` | `Admin/SertifikatController2.delete` |
| GET | `/api/migrasi/admin/background/list` | `Admin/BackgroundController.list` |
| POST | `/api/migrasi/admin/background/store_background` | `Admin/BackgroundController.store_background` |
| GET | `/api/migrasi/admin/background/edit_background` | `Admin/BackgroundController.edit_background` |
| POST | `/api/migrasi/admin/background/update_background` | `Admin/BackgroundController.update_background` |
| DELETE | `/api/migrasi/admin/background/delete` | `Admin/BackgroundController.delete` |
| GET | `/api/migrasi/admin/logo/list` | `Admin/LogoController.list` |
| GET | `/api/migrasi/admin/logo/listke2` | `Admin/LogoController.listke2` |
| POST | `/api/migrasi/admin/logo/store_logo` | `Admin/LogoController.store_logo` |
| GET | `/api/migrasi/admin/logo/edit_logo` | `Admin/LogoController.edit_logo` |
| POST | `/api/migrasi/admin/logo/update_logo` | `Admin/LogoController.update_logo` |
| DELETE | `/api/migrasi/admin/logo/delete` | `Admin/LogoController.delete` |
| GET | `/api/migrasi/admin/ttd/list` | `Admin/TtdController.list` |
| GET | `/api/migrasi/admin/ttd/listke2` | `Admin/TtdController.listke2` |
| POST | `/api/migrasi/admin/ttd/store_ttd` | `Admin/TtdController.store_ttd` |
| GET | `/api/migrasi/admin/ttd/edit_ttd` | `Admin/TtdController.edit_ttd` |
| POST | `/api/migrasi/admin/ttd/update_ttd` | `Admin/TtdController.update_ttd` |
| DELETE | `/api/migrasi/admin/ttd/delete` | `Admin/TtdController.delete` |

## vidcon (15)

Jadwal vidcon dan live video.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/admin/vidcon/TampilJadwal` | `Admin/VidconController.TampilJadwal` |
| GET | `/api/migrasi/admin/vidcon/Get_Guru` | `Admin/VidconController.Get_Guru` |
| GET | `/api/migrasi/admin/vidcon/Get_kelas` | `Admin/VidconController.Get_kelas` |
| GET | `/api/migrasi/admin/vidcon/Get_jenis_ujian` | `Admin/VidconController.Get_jenis_ujian` |
| POST | `/api/migrasi/admin/vidcon/store_vidcon` | `Admin/VidconController.store_vidcon` |
| GET | `/api/migrasi/admin/vidcon/list_peserta` | `Admin/VidconController.list_peserta` |
| GET | `/api/migrasi/admin/vidcon/add_peserta` | `Admin/VidconController.add_peserta` |
| GET | `/api/migrasi/admin/vidcon/remove_peserta` | `Admin/VidconController.remove_peserta` |
| GET | `/api/migrasi/admin/vidcon/del_vidcon` | `Admin/VidconController.del_vidcon` |
| GET | `/api/migrasi/admin/vidcon/edit_vidcon` | `Admin/VidconController.edit_vidcon` |
| POST | `/api/migrasi/admin/vidcon/update_vidcon` | `Admin/VidconController.update_vidcon` |
| GET | `/api/migrasi/live` | `Home/LiveVideo.getAllVideo` |
| GET | `/api/migrasi/live/now` | `Home/LiveVideo.getLive` |
| GET | `/api/migrasi/live/recent` | `Home/LiveVideo.getRecent` |
| GET | `/api/migrasi/live/scheduled` | `Home/LiveVideo.getScheduled` |

## konten (83)

Materi, peraturan, video, slider, halaman depan.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/home/runningtext` | `Admin/RunningTextController.joinText` |
| GET | `/api/migrasi/home/InfoPeserta/:id` | `Home/HomeController.InfoPeserta` |
| GET | `/api/migrasi/home/slider` | `Home/HomeController.slider` |
| GET | `/api/migrasi/home/info` | `Home/HomeController.info` |
| GET | `/api/migrasi/home/slider_berita` | `Home/HomeController.slider_berita` |
| GET | `/api/migrasi/home/saham` | `Home/HomeController.saham` |
| GET | `/api/migrasi/home/text_agreement` | `Home/HomeController.text_agreement` |
| GET | `/api/migrasi/home/artikel` | `Home/HomeController.artikel` |
| GET | `/api/migrasi/home/kolom` | `Home/HomeController.kolom` |
| GET | `/api/migrasi/home/youtube` | `Home/HomeController.youtube` |
| GET | `/api/migrasi/home/data_materi` | `Home/HomeController.data_materi` |
| GET | `/api/migrasi/home/peraturan/:id` | `Home/HomeController.peraturan` |
| GET | `/api/migrasi/home/dokumentasi/:id` | `Home/HomeController.dokumentasi` |
| GET | `/api/migrasi/home/video/:id` | `Home/HomeController.video` |
| GET | `/api/migrasi/home/berita/:id` | `Home/HomeController.berita` |
| GET | `/api/migrasi/home/mobile/berita/:id` | `Home/HomeController.beritaMobile` |
| POST | `/api/migrasi/home/mobile/Latihan` | `Home/HomeController.LatihanMobile` |
| GET | `/api/migrasi/home/subscriber` | `Home/HomeController.subscriber` |
| GET | `/api/migrasi/home/cekusername` | `Home/HomeController.cekusername` |
| GET | `/api/migrasi/home/submit_materi` | `Home/HomeController.submit_materi` |
| GET | `/api/migrasi/home/close_Read` | `Home/HomeController.close_Read` |
| GET | `/api/migrasi/home/question` | `Home/HomeController.question` |
| GET | `/api/migrasi/home/list_suara` | `Home/HomeController.list_suara` |
| GET | `/api/migrasi/home/list_kolom` | `Home/HomeController.list_kolom` |
| GET | `/api/migrasi/home/news-ticker` | `Home/HomeController.newsTicker` |
| GET | `/api/migrasi/home/glossary` | `Home/HomeController.glossary` |
| GET | `/api/migrasi/admin/slider/slide/:page` | `Admin/SlideerController.slide` |
| POST | `/api/migrasi/admin/slider/updatestatus` | `Admin/SlideerController.updatestatus` |
| POST | `/api/migrasi/admin/slider/store_slider` | `Admin/SlideerController.store_slider` |
| GET | `/api/migrasi/admin/slider/edit_slider` | `Admin/SlideerController.edit_slider` |
| POST | `/api/migrasi/admin/slider/update_slider` | `Admin/SlideerController.update_slider` |
| GET | `/api/migrasi/admin/runningtext` | `Admin/RunningTextController.getAll` |
| POST | `/api/migrasi/admin/runningtext/toggle` | `Admin/RunningTextController.toggleText` |
| POST | `/api/migrasi/admin/runningtext` | `Admin/RunningTextController.insert` |
| GET | `/api/migrasi/admin/informasi/TampilInformasi/:id` | `Admin/InformasiController.TampilInformasi` |
| POST | `/api/migrasi/admin/informasi/StoreInformasi` | `Admin/InformasiController.StoreInformasi` |
| GET | `/api/migrasi/admin/informasi/EditInformasi/:id` | `Admin/InformasiController.EditInformasi` |
| POST | `/api/migrasi/admin/informasi/UpdateInformasi` | `Admin/InformasiController.UpdateInformasi` |
| GET | `/api/migrasi/admin/informasi/DeleteInformasi/:id` | `Admin/InformasiController.DeleteInformasi` |
| GET | `/api/migrasi/admin/materi/TampilMateri/:page` | `Admin/MateriController.TampilMateri` |
| POST | `/api/migrasi/admin/materi/UpdateStatus` | `Admin/MateriController.UpdateStatus` |
| POST | `/api/migrasi/admin/materi/StoreMateri` | `Admin/MateriController.StoreMateri` |
| GET | `/api/migrasi/admin/materi/EditMateri/:id` | `Admin/MateriController.EditMateri` |
| POST | `/api/migrasi/admin/materi/UpdateMateri` | `Admin/MateriController.UpdateMateri` |
| GET | `/api/migrasi/admin/peraturan/TampilPeraturan/:page` | `Admin/PeraturanController.TampilPeraturan` |
| POST | `/api/migrasi/admin/peraturan/UpdateStatus` | `Admin/PeraturanController.UpdateStatus` |
| POST | `/api/migrasi/admin/peraturan/StorePeraturan` | `Admin/PeraturanController.StorePeraturan` |
| GET | `/api/migrasi/admin/peraturan/EditPeraturan/:id` | `Admin/PeraturanController.EditPeraturan` |
| POST | `/api/migrasi/admin/peraturan/UpdatePeraturan` | `Admin/PeraturanController.UpdatePeraturan` |
| GET | `/api/migrasi/admin/dokumentasi/TampilDokumentasi/:page` | `Admin/DokumentasiController.TampilDokumentasi` |
| POST | `/api/migrasi/admin/dokumentasi/UpdateStatus` | `Admin/DokumentasiController.UpdateStatus` |
| POST | `/api/migrasi/admin/dokumentasi/StoreDokumentasi` | `Admin/DokumentasiController.StoreDokumentasi` |
| GET | `/api/migrasi/admin/dokumentasi/EditDokumentasi/:id` | `Admin/DokumentasiController.EditDokumentasi` |
| POST | `/api/migrasi/admin/dokumentasi/UpdateDokumentasi` | `Admin/DokumentasiController.UpdateDokumentasi` |
| GET | `/api/migrasi/admin/video/TampilVideo/:page` | `Admin/VideoController.TampilVideo` |
| POST | `/api/migrasi/admin/video/UpdateStatus` | `Admin/VideoController.UpdateStatus` |
| POST | `/api/migrasi/admin/video/StoreVideo` | `Admin/VideoController.StoreVideo` |
| GET | `/api/migrasi/admin/video/EditVideo/:id` | `Admin/VideoController.EditVideo` |
| GET | `/api/migrasi/admin/video/delVideo/:id` | `Admin/VideoController.delVideo` |
| POST | `/api/migrasi/admin/video/UpdateVideo` | `Admin/VideoController.UpdateVideo` |
| POST | `/api/migrasi/admin/berita/StoreVideo` | `Admin/VideoController.StoreVideo` |
| GET | `/api/migrasi/admin/agreement/TampilAgreement` | `Admin/AgreementController.TampilAgreement` |
| POST | `/api/migrasi/admin/agreement/UpdateAgreement` | `Admin/AgreementController.UpdateAgreement` |
| GET | `/api/migrasi/admin/halaman/depan/tampil` | `Admin/HalamanDepanController.HalamanDepanTampil` |
| POST | `/api/migrasi/admin/halaman/depan/update` | `Admin/HalamanDepanController.UpdateHalamanDepan` |
| POST | `/api/migrasi/admin/halaman/depan/insert` | `Admin/HalamanDepanController.InsertHalamanDepan` |
| GET | `/api/migrasi/admin/halaman/depan/delete/:id` | `Admin/HalamanDepanController.DeleteHalamanDepan` |
| GET | `/api/migrasi/admin/halaman/depan/update_foto` | `Admin/HalamanDepanController.update_foto` |
| GET | `/api/migrasi/admin/halaman/depan/youtube` | `Admin/HalamanDepanController.youtube` |
| POST | `/api/migrasi/admin/halaman/depan/StoreYoutube` | `Admin/HalamanDepanController.StoreYoutube` |
| GET | `/api/migrasi/admin/halaman/depan/StatusYoutube` | `Admin/HalamanDepanController.StatusYoutube` |
| GET | `/api/migrasi/admin/halaman/depan/EditYoutube/:id` | `Admin/HalamanDepanController.EditYoutube` |
| POST | `/api/migrasi/admin/halaman/depan/UpdateYoutube` | `Admin/HalamanDepanController.UpdateYoutube` |
| GET | `/api/migrasi/admin/halaman/depan/DeleteYoutube/:id` | `Admin/HalamanDepanController.DeleteYoutube` |
| GET | `/api/migrasi/admin/halaman/depan/news-ticker` | `Admin/HalamanDepanController.getNewsTickerDate` |
| PATCH | `/api/migrasi/admin/halaman/depan/news-ticker` | `Admin/HalamanDepanController.updateNewsTicker` |
| GET | `/api/migrasi/admin/buku/tamu/tampil` | `Admin/BukuTamuController.tampil` |
| GET | `/api/migrasi/home/floatingvideo/setting` | `Home/FloatingVideoController.setting` |
| GET | `/api/migrasi/admin/floatingvideo/:id?` | `Admin/FloatingVideoController.get_video` |
| POST | `/api/migrasi/admin/floatingvideo` | `Admin/FloatingVideoController.add_video` |
| PATCH | `/api/migrasi/admin/floatingvideo/:id` | `Admin/FloatingVideoController.update_video` |
| DELETE | `/api/migrasi/admin/floatingvideo/:id` | `Admin/FloatingVideoController.delete_video` |
| POST | `/api/migrasi/admin/floatingvideo/update` | `Admin/FloatingVideoController.update` |

## berita (60)

Berita, editor, komentar.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/admin/berita/BeritaTampil` | `Admin/BeritaController.BeritaTampil` |
| GET | `/api/migrasi/admin/berita/BeritaView/:id` | `Admin/BeritaController.BeritaView` |
| GET | `/api/migrasi/admin/berita/Category` | `Admin/BeritaController.Category` |
| GET | `/api/migrasi/admin/berita/TambahAkses/:id` | `Admin/BeritaController.TambahAkses` |
| GET | `/api/migrasi/admin/berita/pelanggan` | `Admin/BeritaController.pelanggan` |
| GET | `/api/migrasi/admin/berita/pembelianberita1` | `Admin/BeritaController.pembelianberita1` |
| GET | `/api/migrasi/admin/berita/pembayaranberhasil` | `Admin/BeritaController.pembayaranberhasil` |
| GET | `/api/migrasi/admin/berita/pembayaranverifikasi` | `Admin/BeritaController.pembayaranverifikasi` |
| GET | `/api/migrasi/admin/berita/pembayaranbelum` | `Admin/BeritaController.pembayaranbelum` |
| GET | `/api/migrasi/admin/berita/pembelianberita2` | `Admin/BeritaController.pembelianberita2` |
| GET | `/api/migrasi/admin/berita/edit_transaksi1/:id` | `Admin/BeritaController.edit_transaksi1` |
| GET | `/api/migrasi/admin/berita/edit_transaksi2/:id` | `Admin/BeritaController.edit_transaksi2` |
| GET | `/api/migrasi/admin/berita/edit_transaksi` | `Admin/BeritaController.edit_transaksi` |
| GET | `/api/migrasi/admin/berita/Update_transaksi` | `Admin/BeritaController.Update_transaksi` |
| GET | `/api/migrasi/admin/berita/paket_berita` | `Admin/BeritaController.paket_berita` |
| GET | `/api/migrasi/admin/berita/get_paket` | `Admin/BeritaController.get_paket` |
| GET | `/api/migrasi/admin/berita/store_paket` | `Admin/BeritaController.store_paket` |
| GET | `/api/migrasi/admin/berita/get_kategori` | `Admin/BeritaController.get_kategori` |
| GET | `/api/migrasi/admin/berita/edit_paket` | `Admin/BeritaController.edit_paket` |
| GET | `/api/migrasi/admin/berita/update_paket` | `Admin/BeritaController.update_paket` |
| POST | `/api/migrasi/admin/berita/bukti_bayar` | `Admin/BeritaController.bukti_bayar` |
| GET | `/api/migrasi/admin/berita/detail_langganan` | `Admin/BeritaController.detail_langganan` |
| GET | `/api/migrasi/admin/berita/set_status_aktif` | `Admin/BeritaController.set_status_aktif` |
| GET | `/api/migrasi/admin/berita/get_saham` | `Admin/BeritaController.get_saham` |
| GET | `/api/migrasi/admin/berita/store_saham` | `Admin/BeritaController.store_saham` |
| GET | `/api/migrasi/admin/berita/edit_saham` | `Admin/BeritaController.edit_saham` |
| GET | `/api/migrasi/admin/berita/update_saham` | `Admin/BeritaController.update_saham` |
| GET | `/api/migrasi/admin/berita/formeditor` | `Admin/EditorController.formeditor` |
| POST | `/api/migrasi/admin/berita/store_editor` | `Admin/EditorController.store_editor` |
| GET | `/api/migrasi/admin/berita/statusaktif` | `Admin/EditorController.statusaktif` |
| GET | `/api/migrasi/admin/berita/edit_editor` | `Admin/EditorController.edit_editor` |
| POST | `/api/migrasi/admin/berita/update_editor` | `Admin/EditorController.update_editor` |
| GET | `/api/migrasi/admin/berita/delete_editor` | `Admin/EditorController.delete_editor` |
| GET | `/api/migrasi/admin/berita/berita_editor` | `Admin/EditorController.berita_editor` |
| GET | `/api/migrasi/admin/berita/status_editor_berita` | `Admin/EditorController.status_editor_berita` |
| GET | `/api/migrasi/admin/berita/suara` | `Admin/EditorController.suara` |
| GET | `/api/migrasi/admin/berita/emiten` | `Admin/EditorController.emiten` |
| GET | `/api/migrasi/admin/berita/artikel` | `Admin/EditorController.artikel` |
| GET | `/api/migrasi/admin/berita/bursa` | `Admin/EditorController.bursa` |
| GET | `/api/migrasi/admin/berita/kolom` | `Admin/EditorController.kolom` |
| GET | `/api/migrasi/admin/berita/list_foto/:id` | `Admin/EditorController.list_foto` |
| GET | `/api/migrasi/admin/berita/foto` | `Admin/EditorController.foto` |
| GET | `/api/migrasi/editor/index` | `Home/EditorController.index` |
| POST | `/api/migrasi/editor/store_berita` | `Home/EditorController.store_berita` |
| GET | `/api/migrasi/editor/upload/:id` | `Home/EditorController.upload` |
| POST | `/api/migrasi/editor/store_image` | `Home/EditorController.store_image` |
| GET | `/api/migrasi/editor/hapus_foto/:id` | `Home/EditorController.hapus_foto` |
| GET | `/api/migrasi/editor/suara` | `Home/EditorController.suara` |
| POST | `/api/migrasi/editor/store_suara` | `Home/EditorController.store_suara` |
| GET | `/api/migrasi/editor/edit_suara/:id` | `Home/EditorController.edit_suara` |
| POST | `/api/migrasi/editor/update_suara` | `Home/EditorController.update_suara` |
| GET | `/api/migrasi/editor/emiten` | `Home/EditorController.emiten` |
| POST | `/api/migrasi/editor/store_emiten` | `Home/EditorController.store_emiten` |
| GET | `/api/migrasi/editor/bursa` | `Home/EditorController.bursa` |
| POST | `/api/migrasi/editor/store_bursa` | `Home/EditorController.store_bursa` |
| GET | `/api/migrasi/editor/kolom` | `Home/EditorController.kolom` |
| POST | `/api/migrasi/editor/store_kolom` | `Home/EditorController.store_kolom` |
| GET | `/api/migrasi/home/komentar/:id` | `Home/KomentarController.get_all` |
| POST | `/api/migrasi/home/komentar` | `Home/KomentarController.insert` |
| POST | `/api/migrasi/home/komentar/like` | `Home/KomentarController.like_komentar` |

## langganan (21)

Paket, order, dan pembayaran berita.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/langganan/pembayaranberhasil` | `Home/LanggananController.pembayaranberhasil` |
| GET | `/api/migrasi/langganan/pembayaranverifikasi` | `Home/LanggananController.pembayaranverifikasi` |
| GET | `/api/migrasi/langganan/pembayaranbelum` | `Home/LanggananController.pembayaranbelum` |
| GET | `/api/migrasi/langganan/paket_subscribe` | `Home/LanggananController.paket_subscribe` |
| GET | `/api/migrasi/langganan/tambah_paket` | `Home/LanggananController.tambah_paket` |
| POST | `/api/migrasi/langganan/bukti_bayar` | `Home/LanggananController.bukti_bayar` |
| GET | `/api/migrasi/langganan/beritaprice` | `Home/LanggananController.beritaprice` |
| GET | `/api/migrasi/langganan/noinvoice` | `Home/LanggananController.noinvoice` |
| GET | `/api/migrasi/langganan/expireddatalb/:id` | `Home/LanggananController.expireddatalb` |
| GET | `/api/migrasi/langganan/expireddataps/:id` | `Home/LanggananController.expireddataps` |
| GET | `/api/migrasi/langganan/buynews/:id` | `Home/LanggananController.buynews` |
| GET | `/api/migrasi/langganan/newslb/:id` | `Home/LanggananController.newslb` |
| POST | `/api/migrasi/langganan/storeorderberita` | `Home/LanggananController.storeorderberita` |
| POST | `/api/migrasi/langganan/storeorderberitalb` | `Home/LanggananController.storeorderberitalb` |
| GET | `/api/migrasi/langganan/infouserlangganan/:id` | `Home/LanggananController.infouserlangganan` |
| GET | `/api/migrasi/langganan/infouserpeserta1/:id` | `Home/LanggananController.infouserpeserta1` |
| GET | `/api/migrasi/langganan/pembelianberita/:id` | `Home/LanggananController.pembelianberita` |
| GET | `/api/migrasi/langganan/pembelianberitalb/:id` | `Home/LanggananController.pembelianberitalb` |
| POST | `/api/migrasi/langganan/updateorderberita` | `Home/LanggananController.updateorderberita` |
| POST | `/api/migrasi/langganan/pembayaranberita` | `Home/LanggananController.pembayaranberita` |
| POST | `/api/migrasi/langganan/settlementberita` | `Home/LanggananController.settlementberita` |

## Tidak dipetakan (4)

Kode percobaan di API lama.

| Method | URL | Handler lama |
|---|---|---|
| GET | `/api/migrasi/home/pusher` | `Home/EventController.index` |
| GET | `/api/migrasi/home/check-news` | `Home/EventController.checkNews` |
| GET | `/api/test` | `Home/TestController.test` |
| POST | `/api/test` | `Home/TestController.decrypt` |
