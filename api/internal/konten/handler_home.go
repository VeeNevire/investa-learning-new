package konten

import (
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

func (h *Handler) infoPeserta(w http.ResponseWriter, r *http.Request) error {
	info, err := h.svc.InfoPeserta(r.Context(), r.PathValue("id"), time.Now())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"data_peseta":  info.Peserta, // ejaan API lama
		"data_ujian":   info.JenisUjian,
		"soal_latihan": info.Latihan,
		"soal_tryout":  info.Tryout,
	})
}

func (h *Handler) latihanMobile(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	peserta, pelajaran, err := h.svc.LatihanMobile(r.Context(), in.Str("uid"), in.Str("jenis"))
	if err != nil {
		return writeFailure(w, r, err, httpx.M{"status": 500, "data": httpx.M{}})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status": 200,
		"data":   httpx.M{"dataPeserta": peserta, "dataLatihan": pelajaran},
	})
}

func (h *Handler) subscribe(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	baru, err := h.svc.Subscribe(r.Context(), in.Str("email"), time.Now())
	if err != nil {
		return err
	}
	if !baru {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": false, "responses": 500, "data": "Error"})
	}
	return writeOK(w, nil, httpx.M{"data": "Success"})
}

func (h *Handler) cekUsername(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	username := in.Str("username")
	dipakai, err := h.svc.IsUsernameTaken(r.Context(), username)
	if err != nil {
		return err
	}
	if dipakai {
		return httpx.JSON(w, http.StatusOK, httpx.M{
			"status": false, "responses": 500,
			"data": "username " + username + " sudah digunakan. Silahkan username nama lain. Terima kasih.",
		})
	}
	return writeOK(w, nil, httpx.M{"data": ""})
}

func (h *Handler) storeQuestion(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	id, err := h.svc.Insert(r.Context(), TabelQuestion, in.Pick(map[string]string{
		"nama": "nama", "email": "email", "telp": "telp", "question": "question",
	}))
	return writeOK(w, err, httpx.M{"question": id})
}

func (h *Handler) infoBerita(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	info, err := h.svc.InfoBerita(r.Context(), FilterInfo{
		Jenis: in.Str("jenis"), ID: in.Str("id"), Cari: in.Str("search"), Tanggal: in.Str("tanggal"),
		Page: in.Int("page"), Limit: in.Int("limit"),
	})
	if err != nil {
		kosong := []row.Row{}
		return writeFailure(w, r, err, httpx.M{
			"status": 500, "berita_local": kosong, "berita_global": kosong, "berita": kosong, "tanggal": kosong,
		})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status":        200,
		"berita_local":  info.Lokal,
		"berita_global": info.Global,
		"berita":        [][]row.Row{append(append([]row.Row{}, info.Lokal...), info.Global...)},
		"tanggal":       info.Tanggal,
	})
}

func (h *Handler) sliderBerita(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListBeritaUtama(r.Context(), 5)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "data": data})
}

func (h *Handler) bacaBerita(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	data, err := h.svc.BacaBerita(r.Context(), r.PathValue("id"), in.Pick(map[string]string{"ip_address": "ip"}))
	return writeRow(w, data, err)
}

func (h *Handler) beritaMobile(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Find(r.Context(), TabelBerita, r.PathValue("id"))
	if err != nil {
		return err
	}
	if data == nil {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 500, "data": "Not Found"})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "data": data})
}

func (h *Handler) suaraInvestor(limit int) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.SuaraInvestor(r.Context(), limit)
		return writeOK(w, err, httpx.M{"data": data})
	}
}

func (h *Handler) kolomEditor(limit int) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.KolomEditor(r.Context(), limit)
		return writeOK(w, err, httpx.M{"data": data})
	}
}

func (h *Handler) newsTicker(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.NewsTicker(r.Context(), time.Now())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status": "success", "code": 200, "message": "OK", "count": len(data), "data": data,
	})
}

func (h *Handler) glossary(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Glossary(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": "success", "code": 200, "data": data})
}

func (h *Handler) ringkasanDagang(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.RingkasanDagang(r.Context())
	return writeOK(w, err, httpx.M{
		"saham": d["saham"], "komoditas": d["komoditas"], "currency": d["currency"],
		"datasaham": d["datasaham"], "datakomoditas": d["datakomoditas"], "datacurrency": d["datacurrency"],
	})
}

func (h *Handler) youtubeTayang(w http.ResponseWriter, r *http.Request) error {
	y, err := h.svc.YoutubeTayang(r.Context(), time.Now())
	return writeOK(w, err, httpx.M{"data": orEmpty(y.Tayang), "refresh": orEmpty(y.Terakhir), "jamini": y.Jam})
}

// orEmpty mengganti baris yang tidak ada dengan array kosong, seperti API lama.
func orEmpty(data row.Row) any {
	if data == nil {
		return []any{}
	}
	return data
}
