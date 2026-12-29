package peserta

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"time"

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

// Register mendaftarkan route modul peserta.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/peserta/ListPeserta", h.list)
	r.Handle("GET /api/migrasi/admin/peserta/DetailPeserta/{id}", h.detail)
	r.Handle("POST /api/migrasi/admin/peserta/UpdatePeserta", h.update)
	r.Handle("GET /api/migrasi/admin/peserta/DeletePeserta/{id}", h.delete)
	r.Handle("GET /api/migrasi/admin/peserta/UpdateStatus/{status}/{uid}", h.updateStatus)
	r.Handle("GET /api/migrasi/admin/peserta/LogPeserta/{uid}", h.sessions)
	r.Handle("GET /api/migrasi/admin/peserta/background", h.allBackgrounds)

	r.Handle("POST /api/migrasi/home/peserta", h.user)
	r.Handle("PATCH /api/migrasi/home/peserta", h.updateProfile)
	r.Handle("POST /api/migrasi/home/peserta/profile", h.profile)
	r.Handle("GET /api/migrasi/home/peserta/card", h.card)
	r.Handle("POST /api/migrasi/home/peserta/card", h.saveCard)
	r.Handle("PATCH /api/migrasi/home/peserta/card", h.saveCard)
	r.Handle("GET /api/migrasi/home/peserta/card/generate", h.renderCard)
	r.Handle("GET /api/migrasi/home/peserta/background", h.backgrounds)
	r.Handle("POST /api/migrasi/home/peserta/background", h.addBackground)
	r.Handle("GET /api/migrasi/home/peserta/cv/{uid_peserta}", h.cv)
	r.Handle("POST /api/migrasi/home/peserta/cv", h.saveCV)
	r.Handle("GET /api/migrasi/home/peserta/sertifikat", h.certificates)
	r.Handle("POST /api/migrasi/home/peserta/sertifikat", h.addCertificate)
	r.Handle("DELETE /api/migrasi/home/peserta/sertifikat", h.deleteCertificates)
}

// list mengirim baris yang sama di dua key, karena klien ada yang membaca data dan ada yang membaca dataku.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r)
	if err != nil {
		return err
	}
	rows, err := h.svc.List(r.Context(), in.Str("nama"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"data": rows, "dataku": rows})
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.Find(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	exams, err := h.svc.ExamTypes(r.Context())
	if err != nil {
		return err
	}
	classes, err := h.svc.Classes(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"data": rows, "jenis_ujian": exams, "kelas": classes})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid")
	if err != nil {
		return err
	}
	err = h.svc.Update(r.Context(), in.Str("uid"), pick(in, "nama", "password", "kelamin", "institusi", "alamat",
		"email", "telepon", "tgl_lahir", "foto", "kelas", "jenis_ujian", "waktu"))
	return noContent(w, err)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) error {
	return noContent(w, h.svc.Delete(r.Context(), r.PathValue("id")))
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) error {
	return noContent(w, h.svc.Update(r.Context(), r.PathValue("uid"), map[string]any{"statusaktif": r.PathValue("status")}))
}

func (h *Handler) sessions(w http.ResponseWriter, r *http.Request) error {
	uid := r.PathValue("uid")
	rows, err := h.svc.Sessions(r.Context(), uid, r.URL.Query().Get("jam24") == "1")
	if err != nil {
		return err
	}
	total, err := h.svc.SessionTotals(r.Context(), uid)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"data": rows, "jam": total["jam"], "menit": total["menit"], "detik": total["detik"]})
}

func (h *Handler) allBackgrounds(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.Backgrounds(r.Context())
	return reply(w, rows, err)
}

func (h *Handler) user(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid")
	if err != nil {
		return err
	}
	user, err := h.svc.Active(r.Context(), in.Str("uid"))
	return reply(w, user, err)
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid")
	if err != nil {
		return err
	}
	err = h.svc.Update(r.Context(), in.Str("uid"), pick(in, "userid", "password", "nama", "email", "institusi", "profesi",
		"tgl_lahir", "kelamin", "telepon", "alamat", "jenis_ujian", "jenis_ujian_temp", "kelas_temp", "foto"))
	return reply(w, nil, err)
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid")
	if err != nil {
		return err
	}
	profile, err := h.svc.Profile(r.Context(), in.Str("uid"), in.Str("password"))
	if err == nil && profile == nil {
		return reply(w, "User Not Found", nil)
	}
	return reply(w, profile, err)
}

func (h *Handler) card(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid_peserta")
	if err != nil {
		return err
	}
	card, err := h.svc.Card(r.Context(), in.Str("uid_peserta"))
	return reply(w, orEmpty(card), err)
}

func (h *Handler) saveCard(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid_peserta")
	if err != nil {
		return err
	}
	saved, err := h.svc.SaveCard(r.Context(), in.Str("uid_peserta"), pick(in, "qr_position", "background", "password"))
	delete(saved, "password")
	return reply(w, saved, err)
}

func (h *Handler) renderCard(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid_peserta")
	if err != nil {
		return err
	}
	image, err := h.svc.RenderCard(r.Context(), in.Str("uid_peserta"))
	if err != nil {
		return fail(err)
	}
	http.ServeContent(w, r, "kartu.png", time.Time{}, bytes.NewReader(image))
	return nil
}

func (h *Handler) backgrounds(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid_peserta")
	if err != nil {
		return err
	}
	rows, err := h.svc.BackgroundsFor(r.Context(), in.Str("uid_peserta"))
	return reply(w, rows, err)
}

func (h *Handler) addBackground(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r)
	if err != nil {
		return err
	}
	return reply(w, nil, h.svc.InsertBackground(r.Context(), pick(in, "uid_peserta", "instansi", "image")))
}

func (h *Handler) cv(w http.ResponseWriter, r *http.Request) error {
	cv, err := h.svc.CV(r.Context(), r.PathValue("uid_peserta"))
	return reply(w, orEmpty(cv), err)
}

func (h *Handler) saveCV(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r, "uid_peserta")
	if err != nil {
		return err
	}
	return reply(w, nil, h.svc.SaveCV(r.Context(), in.Str("uid_peserta"), pick(in, "image")))
}

// certificates mengirim satu objek jika klien menyebut id, selain itu daftar.
func (h *Handler) certificates(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r)
	if err != nil {
		return err
	}
	rows, err := h.svc.Certificates(r.Context(), filter(in, "uid_peserta", "id"))
	if err != nil || in.Str("id") == "" {
		return reply(w, rows, err)
	}
	if len(rows) == 0 {
		return reply(w, nil, nil)
	}
	return reply(w, rows[0], nil)
}

func (h *Handler) addCertificate(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r)
	if err != nil {
		return err
	}
	id, err := h.svc.InsertCertificate(r.Context(), pick(in, "uid_peserta", "acara", "judul", "sertifikat"))
	return reply(w, []int64{id}, err)
}

// deleteCertificates menolak request tanpa uid_peserta dan tanpa id, juga yang dikirim kosong. API lama menghapus semua sertifikat.
func (h *Handler) deleteCertificates(w http.ResponseWriter, r *http.Request) error {
	in, err := read(r)
	if err != nil {
		return err
	}
	where := filter(in, "uid_peserta", "id")
	if uid, sent := where["uid_peserta"]; len(where) == 0 || sent && uid == "" {
		return httpx.Fail(http.StatusBadRequest, "Input uid_peserta atau id wajib dikirim")
	}
	if in.Has("id") {
		if _, err := httpx.ID(in.Str("id")); err != nil {
			return err
		}
	}
	n, err := h.svc.DeleteCertificates(r.Context(), where)
	return reply(w, n, err)
}

// read membaca input dan memastikan kunci di required ikut dikirim.
func read(r *http.Request, required ...string) (httpx.Input, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	return in, in.Require(required...)
}

// pick menyalin kunci yang dikirim klien menjadi nilai kolom bernama sama.
func pick(in httpx.Input, keys ...string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := in[k]; ok {
			out[k] = v
		}
	}
	return out
}

// filter seperti pick, tetapi untuk WHERE. Nilainya selalu teks: false dari JSON menjadi 0 di MySQL,
// dan kolom CHAR yang tidak diawali angka dianggap sama dengan 0.
func filter(in httpx.Input, keys ...string) map[string]any {
	out := pick(in, keys...)
	for k := range out {
		out[k] = in.Str(k)
	}
	return out
}

func orEmpty(r row.Row) row.Row {
	if r == nil {
		return row.Row{}
	}
	return r
}

// reply menulis bentuk respons yang dipakai hampir semua route di sini.
func reply(w http.ResponseWriter, data any, err error) error {
	if err != nil {
		return fail(err)
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": data})
}

// noContent menjawab 204, seperti controller lama yang tidak mengembalikan apa pun.
func noContent(w http.ResponseWriter, err error) error {
	if err != nil {
		return fail(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// fail memberi pesan untuk kegagalan yang boleh dilihat klien.
func fail(err error) error {
	switch {
	case errors.Is(err, ErrNoFields):
		return httpx.Fail(http.StatusBadRequest, "Tidak ada data yang diubah")
	case errors.Is(err, ErrNoUID):
		return httpx.Fail(http.StatusBadRequest, "Input uid peserta wajib dikirim")
	case errors.Is(err, ErrNoCard):
		return httpx.Fail(http.StatusNotFound, "Peserta belum punya kartu")
	case errors.Is(err, ErrNoBackground):
		slog.Error("kartu peserta", "err", err)
		return httpx.Fail(http.StatusInternalServerError, "File latar kartu tidak ditemukan di server")
	}
	return err
}
