package konten

import (
	"fmt"
	"log/slog"
	"maps"
	"net/http"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

// Handler membaca request, memanggil Service, dan menulis JSON.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register mendaftarkan route modul konten. Kunci di belakang withInput wajib dikirim klien.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/home/runningtext", h.joinRunningText)
	r.Handle("GET /api/migrasi/home/InfoPeserta/{id}", h.infoPeserta)
	r.Handle("GET /api/migrasi/home/slider", h.sliderAktif)
	r.Handle("GET /api/migrasi/home/info", withInput(h.infoBerita))
	r.Handle("GET /api/migrasi/home/slider_berita", h.sliderBerita)
	r.Handle("GET /api/migrasi/home/saham", h.ringkasanDagang)
	r.Handle("GET /api/migrasi/home/text_agreement", h.showAgreement)
	r.Handle("GET /api/migrasi/home/artikel", h.suaraInvestor(3))
	r.Handle("GET /api/migrasi/home/kolom", h.kolomEditor(3))
	r.Handle("GET /api/migrasi/home/youtube", h.youtubeTayang)
	r.Handle("GET /api/migrasi/home/data_materi", withInput(h.materiPeserta, "jenis_ujian", "uid"))
	r.Handle("GET /api/migrasi/home/peraturan/{id}", h.unduhanAktif(TabelPeraturan))
	r.Handle("GET /api/migrasi/home/dokumentasi/{id}", h.unduhanAktif(TabelDokumentasi))
	r.Handle("GET /api/migrasi/home/video/{id}", h.videoAktif)
	r.Handle("GET /api/migrasi/home/berita/{id}", withInput(h.bacaBerita))
	r.Handle("GET /api/migrasi/home/mobile/berita/{id}", h.beritaMobile)
	r.Handle("POST /api/migrasi/home/mobile/Latihan", withInput(h.latihanMobile))
	r.Handle("GET /api/migrasi/home/subscriber", withInput(h.subscribe, "email"))
	r.Handle("GET /api/migrasi/home/cekusername", withInput(h.cekUsername, "username"))
	r.Handle("GET /api/migrasi/home/submit_materi", withInput(h.mulaiMateri))
	r.Handle("GET /api/migrasi/home/close_Read", withID("id_materi_submit", h.selesaiMateri))
	r.Handle("GET /api/migrasi/home/question", withInput(h.storeQuestion))
	r.Handle("GET /api/migrasi/home/list_suara", h.suaraInvestor(10))
	r.Handle("GET /api/migrasi/home/list_kolom", h.kolomEditor(10))
	r.Handle("GET /api/migrasi/home/news-ticker", h.newsTicker)
	r.Handle("GET /api/migrasi/home/glossary", h.glossary)
	r.Handle("GET /api/migrasi/home/floatingvideo/setting", h.floatingVideoAktif)

	r.Handle("GET /api/migrasi/admin/slider/slide/{page}", h.listSlider)
	r.Handle("POST /api/migrasi/admin/slider/updatestatus", withID("no_image", h.updateStatusSlider, "status"))
	r.Handle("POST /api/migrasi/admin/slider/store_slider", withInput(h.storeSlider))
	r.Handle("GET /api/migrasi/admin/slider/edit_slider", withInput(h.editSlider, "no_image"))
	r.Handle("POST /api/migrasi/admin/slider/update_slider", withID("no_image", h.updateSlider))

	r.Handle("GET /api/migrasi/admin/runningtext", h.listRunningText)
	r.Handle("POST /api/migrasi/admin/runningtext/toggle", withID("id", h.toggleRunningText, "status"))
	r.Handle("POST /api/migrasi/admin/runningtext", withInput(h.storeRunningText))

	r.Handle("GET /api/migrasi/admin/informasi/TampilInformasi/{id}", h.listInformasi)
	r.Handle("POST /api/migrasi/admin/informasi/StoreInformasi", withInput(h.storeInformasi))
	r.Handle("GET /api/migrasi/admin/informasi/EditInformasi/{id}", h.edit(TabelInfo))
	r.Handle("POST /api/migrasi/admin/informasi/UpdateInformasi", withID("id", h.updateInformasi))
	r.Handle("GET /api/migrasi/admin/informasi/DeleteInformasi/{id}", withParamID(h.deleteInformasi))

	r.Handle("GET /api/migrasi/admin/materi/TampilMateri/{page}", h.listUnduhan(TabelMateri))
	r.Handle("POST /api/migrasi/admin/materi/UpdateStatus", h.updateStatusUnduhan(TabelMateri))
	r.Handle("POST /api/migrasi/admin/materi/StoreMateri", h.storeUnduhan(TabelMateri))
	r.Handle("GET /api/migrasi/admin/materi/EditMateri/{id}", h.edit(TabelMateri))
	r.Handle("POST /api/migrasi/admin/materi/UpdateMateri", h.updateUnduhan(TabelMateri))
	r.Handle("GET /api/migrasi/admin/peraturan/TampilPeraturan/{page}", h.listUnduhan(TabelPeraturan))
	r.Handle("POST /api/migrasi/admin/peraturan/UpdateStatus", h.updateStatusUnduhan(TabelPeraturan))
	r.Handle("POST /api/migrasi/admin/peraturan/StorePeraturan", h.storeUnduhan(TabelPeraturan))
	r.Handle("GET /api/migrasi/admin/peraturan/EditPeraturan/{id}", h.edit(TabelPeraturan))
	r.Handle("POST /api/migrasi/admin/peraturan/UpdatePeraturan", h.updateUnduhan(TabelPeraturan))
	r.Handle("GET /api/migrasi/admin/dokumentasi/TampilDokumentasi/{page}", h.listUnduhan(TabelDokumentasi))
	r.Handle("POST /api/migrasi/admin/dokumentasi/UpdateStatus", h.updateStatusUnduhan(TabelDokumentasi))
	r.Handle("POST /api/migrasi/admin/dokumentasi/StoreDokumentasi", h.storeUnduhan(TabelDokumentasi))
	r.Handle("GET /api/migrasi/admin/dokumentasi/EditDokumentasi/{id}", h.edit(TabelDokumentasi))
	r.Handle("POST /api/migrasi/admin/dokumentasi/UpdateDokumentasi", h.updateUnduhan(TabelDokumentasi))

	r.Handle("GET /api/migrasi/admin/video/TampilVideo/{page}", h.listVideo)
	r.Handle("POST /api/migrasi/admin/video/UpdateStatus", withID("id", h.updateStatusVideo, "status"))
	r.Handle("POST /api/migrasi/admin/video/StoreVideo", withInput(h.storeVideo))
	r.Handle("POST /api/migrasi/admin/berita/StoreVideo", withInput(h.storeVideo))
	r.Handle("GET /api/migrasi/admin/video/EditVideo/{id}", h.edit(TabelVideo))
	r.Handle("GET /api/migrasi/admin/video/delVideo/{id}", withParamID(h.deleteVideo))
	r.Handle("POST /api/migrasi/admin/video/UpdateVideo", withID("id", h.updateVideo))

	r.Handle("GET /api/migrasi/admin/agreement/TampilAgreement", h.showAgreement)
	r.Handle("POST /api/migrasi/admin/agreement/UpdateAgreement", withInput(h.updateAgreement, "agreement"))

	r.Handle("GET /api/migrasi/admin/halaman/depan/tampil", h.listHalamanDepan)
	r.Handle("POST /api/migrasi/admin/halaman/depan/update", withID("id_berita", h.updateHalamanDepan))
	r.Handle("POST /api/migrasi/admin/halaman/depan/insert", withInput(h.storeHalamanDepan))
	r.Handle("GET /api/migrasi/admin/halaman/depan/delete/{id}", withParamID(h.deleteHalamanDepan))
	r.Handle("GET /api/migrasi/admin/halaman/depan/update_foto", withID("id_berita", h.updateFotoHalamanDepan, "image_no"))
	r.Handle("GET /api/migrasi/admin/halaman/depan/youtube", h.listYoutube)
	r.Handle("POST /api/migrasi/admin/halaman/depan/StoreYoutube", withInput(h.storeYoutube, "link"))
	r.Handle("GET /api/migrasi/admin/halaman/depan/StatusYoutube", withID("id_youtube", h.updateStatusYoutube, "status"))
	r.Handle("GET /api/migrasi/admin/halaman/depan/EditYoutube/{id}", h.editYoutube)
	r.Handle("POST /api/migrasi/admin/halaman/depan/UpdateYoutube", withID("id_youtube", h.updateYoutube, "link"))
	r.Handle("GET /api/migrasi/admin/halaman/depan/DeleteYoutube/{id}", withParamID(h.deleteYoutube))
	r.Handle("GET /api/migrasi/admin/halaman/depan/news-ticker", h.showTanggalNewsTicker)
	r.Handle("PATCH /api/migrasi/admin/halaman/depan/news-ticker", withInput(h.updateTanggalNewsTicker, "tanggal"))

	r.Handle("GET /api/migrasi/admin/buku/tamu/tampil", h.listBukuTamu)

	r.Handle("GET /api/migrasi/admin/floatingvideo", h.listFloatingVideo)
	r.Handle("GET /api/migrasi/admin/floatingvideo/{id}", h.showFloatingVideo)
	r.Handle("POST /api/migrasi/admin/floatingvideo", withInput(h.storeFloatingVideo, "link"))
	r.Handle("PATCH /api/migrasi/admin/floatingvideo/{id}", withParamID(withInput(h.updateFloatingVideo)))
	r.Handle("DELETE /api/migrasi/admin/floatingvideo/{id}", withParamID(h.deleteFloatingVideo))
	r.Handle("POST /api/migrasi/admin/floatingvideo/update", withInput(h.updateFloatingSetting))
}

type inputHandler func(w http.ResponseWriter, r *http.Request, in httpx.Input) error

// withInput membaca input dan memastikan kunci wajib dikirim sebelum memanggil next.
func withInput(next inputHandler, wajib ...string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := httpx.ReadInput(r)
		if err != nil {
			return err
		}
		if err := in.Require(wajib...); err != nil {
			return err
		}
		return next(w, r, in)
	}
}

// withID seperti withInput, dan memastikan key berisi ID yang sah sebelum satu baris diubah.
func withID(key string, next inputHandler, wajib ...string) httpx.HandlerFunc {
	return withInput(func(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
		if _, err := httpx.ID(in.Str(key)); err != nil {
			return err
		}
		return next(w, r, in)
	}, wajib...)
}

// withParamID memastikan {id} di URL sah sebelum satu baris diubah atau dihapus.
func withParamID(next httpx.HandlerFunc) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if _, err := httpx.ID(r.PathValue("id")); err != nil {
			return err
		}
		return next(w, r)
	}
}

// pickUpdate seperti in.Pick untuk UPDATE, tetapi menolak jika tidak ada satu kolom pun yang dikirim.
func pickUpdate(in httpx.Input, cols map[string]string) (map[string]any, error) {
	values := in.Pick(cols)
	if len(values) == 0 {
		return nil, httpx.Fail(http.StatusBadRequest, "Tidak ada data yang diubah")
	}
	return values, nil
}

// edit menjawab satu baris tabel, untuk mengisi form ubah di admin.
func (h *Handler) edit(t Tabel) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.Find(r.Context(), t, r.PathValue("id"))
		return writeRow(w, data, err)
	}
}

// writeRow menjawab satu baris, atau 200 tanpa body jika barisnya tidak ada, seperti API lama.
func writeRow(w http.ResponseWriter, data row.Row, err error) error {
	if err != nil || data == nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

// writeOK menjawab {"status": true, "responses": 200} ditambah isi extra.
func writeOK(w http.ResponseWriter, err error, extra httpx.M) error {
	if err != nil {
		return err
	}
	body := httpx.M{"status": true, "responses": 200}
	maps.Copy(body, extra)
	return httpx.JSON(w, http.StatusOK, body)
}

// writeNone menjawab 204, untuk route yang di API lama tidak mengembalikan apa pun.
func writeNone(w http.ResponseWriter, err error) error {
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// writeCount menjawab jumlah baris yang berubah sebagai teks polos.
func writeCount(w http.ResponseWriter, n int64, err error) error {
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = fmt.Fprint(w, n)
	return err
}

// writeFailure mencatat err lalu menjawab HTTP 200 dengan tanda gagal di body, untuk route yang
// di API lama menangkap semua error sendiri.
func writeFailure(w http.ResponseWriter, r *http.Request, err error, body httpx.M) error {
	slog.Error("request gagal", "method", r.Method, "path", r.URL.Path, "err", err)
	return httpx.JSON(w, http.StatusOK, body)
}
