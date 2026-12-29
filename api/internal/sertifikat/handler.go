package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

// Handler membaca request, memanggil Service, dan menulis JSON.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register mendaftarkan route modul sertifikat.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/sertifikat/index", h.listSertifikatPeserta)
	r.Handle("GET /api/migrasi/admin/sertifikat/list", h.listSertifikat)
	r.Handle("GET /api/migrasi/admin/sertifikat/list2", h.listSertifikat2Peserta)
	r.Handle("GET /api/migrasi/admin/sertifikat/koordinator", h.listKoordinator)
	r.Handle("GET /api/migrasi/admin/sertifikat/peserta/{idg}", h.listPesertaKoordinator)
	r.Handle("GET /api/migrasi/admin/sertifikat/peserta/{idg}/{id_template}", h.listPesertaKoordinator)
	r.Handle("GET /api/migrasi/admin/sertifikat/list_peserta", h.listPeserta)
	r.Handle("GET /api/migrasi/admin/sertifikat/list_pelajaran", h.listTryoutSelesai)
	r.Handle("POST /api/migrasi/admin/sertifikat/store", h.storeSertifikat)
	r.Handle("GET /api/migrasi/admin/sertifikat/edit_sertifikat", h.editSertifikat)
	r.Handle("POST /api/migrasi/admin/sertifikat/store_update", h.updateSertifikat)
	r.Handle("DELETE /api/migrasi/admin/sertifikat/delete", h.deleteSertifikat)
	r.Handle("POST /api/migrasi/home/sertifikat/to/professionaldocs", h.addProfessionalDoc)

	r.Handle("GET /api/migrasi/admin/sertifikat/template", h.listTemplate)
	r.Handle("GET /api/migrasi/admin/sertifikat/template/{id}", h.getTemplate)
	r.Handle("GET /api/migrasi/admin/sertifikat/template/{id}/{action}", h.getTemplate)
	r.Handle("POST /api/migrasi/admin/sertifikat/template", h.saveTemplate)

	r.Handle("GET /api/migrasi/admin/sertifikat2/list2", h.listSertifikat2)
	r.Handle("POST /api/migrasi/admin/sertifikat2/store", h.storeSertifikat2)
	r.Handle("GET /api/migrasi/admin/sertifikat2/edit_sertifikat", h.editSertifikat2)
	r.Handle("POST /api/migrasi/admin/sertifikat2/store_update", h.updateSertifikat2)
	r.Handle("DELETE /api/migrasi/admin/sertifikat2/delete", h.deleteSertifikat2)

	r.Handle("GET /api/migrasi/admin/background/list", h.listBackground)
	r.Handle("POST /api/migrasi/admin/background/store_background", h.storeBackground)
	r.Handle("GET /api/migrasi/admin/background/edit_background", h.editBackground)
	r.Handle("POST /api/migrasi/admin/background/update_background", h.updateBackground)
	r.Handle("DELETE /api/migrasi/admin/background/delete", h.deleteBackground)

	r.Handle("GET /api/migrasi/admin/logo/list", h.listLogo)
	r.Handle("GET /api/migrasi/admin/logo/listke2", h.listLogo2)
	r.Handle("POST /api/migrasi/admin/logo/store_logo", h.storeLogo)
	r.Handle("GET /api/migrasi/admin/logo/edit_logo", h.editLogo)
	r.Handle("POST /api/migrasi/admin/logo/update_logo", h.updateLogo)
	r.Handle("DELETE /api/migrasi/admin/logo/delete", h.deleteLogo)

	r.Handle("GET /api/migrasi/admin/ttd/list", h.listTtd)
	r.Handle("GET /api/migrasi/admin/ttd/listke2", h.listTtd2)
	r.Handle("POST /api/migrasi/admin/ttd/store_ttd", h.storeTtd)
	r.Handle("GET /api/migrasi/admin/ttd/edit_ttd", h.editTtd)
	r.Handle("POST /api/migrasi/admin/ttd/update_ttd", h.updateTtd)
	r.Handle("DELETE /api/migrasi/admin/ttd/delete", h.deleteTtd)
}

// readID membaca input id, yang wajib dikirim.
func readID(r *http.Request) (int, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return 0, err
	}
	return in.Int("id"), in.Require("id")
}

// readWriteID seperti readID untuk mengubah atau menghapus: id kosong atau bukan angka ditolak.
func readWriteID(r *http.Request) (int, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return 0, err
	}
	return httpx.ID(in.Str("id"))
}

// readUpdate membaca id dan kolom yang diubah. UPDATE tanpa satu pun kolom ditolak, seperti di API lama.
func readUpdate(r *http.Request, cols map[string]string) (id int, values map[string]any, err error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return 0, nil, err
	}
	values = in.Pick(cols)
	if id, err = httpx.ID(in.Str("id")); err != nil {
		return 0, nil, err
	}
	if len(values) == 0 {
		return 0, nil, httpx.Fail(http.StatusBadRequest, "Tidak ada data yang diubah")
	}
	return id, values, nil
}
