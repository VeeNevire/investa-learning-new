package berita

import (
	"net/http"
	"strings"

	"api-investalearning-go/internal/httpx"
)

func (h *Handler) registerEditor(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/berita/formeditor", h.editorList)
	r.Handle("POST /api/migrasi/admin/berita/store_editor", h.editorSave(false))
	r.Handle("GET /api/migrasi/admin/berita/statusaktif", h.editorActive)
	r.Handle("GET /api/migrasi/admin/berita/edit_editor", h.editorEdit)
	r.Handle("POST /api/migrasi/admin/berita/update_editor", h.editorSave(true))
	r.Handle("GET /api/migrasi/admin/berita/delete_editor", h.editorDelete)
	r.Handle("GET /api/migrasi/admin/berita/berita_editor", h.editorIndex(true))
	r.Handle("GET /api/migrasi/admin/berita/status_editor_berita", h.editorStatus)
	r.Handle("GET /api/migrasi/admin/berita/suara", h.editorCategory(editorSuara, true))
	r.Handle("GET /api/migrasi/admin/berita/emiten", h.editorCategory(editorEmiten, true))
	r.Handle("GET /api/migrasi/admin/berita/artikel", h.editorCategory(editorArtikel, true))
	r.Handle("GET /api/migrasi/admin/berita/bursa", h.editorCategory(editorBursa, true))
	r.Handle("GET /api/migrasi/admin/berita/kolom", h.editorCategory(editorKolom, true))
	r.Handle("GET /api/migrasi/admin/berita/list_foto/{id}", h.editorGallery(true))
	r.Handle("GET /api/migrasi/admin/berita/foto", h.editorGallery(true))

	r.Handle("GET /api/migrasi/editor/index", h.editorIndex(false))
	r.Handle("POST /api/migrasi/editor/store_berita", h.editorStore(0))
	r.Handle("GET /api/migrasi/editor/upload/{id}", h.editorGallery(false))
	r.Handle("POST /api/migrasi/editor/store_image", h.editorImage)
	r.Handle("GET /api/migrasi/editor/hapus_foto/{id}", h.editorDeletePhoto)
	r.Handle("GET /api/migrasi/editor/suara", h.editorCategory(editorSuara, false))
	r.Handle("POST /api/migrasi/editor/store_suara", h.editorStore(editorSuara))
	r.Handle("GET /api/migrasi/editor/edit_suara/{id}", h.editorVoice)
	r.Handle("POST /api/migrasi/editor/update_suara", h.editorUpdateVoice)
	r.Handle("GET /api/migrasi/editor/emiten", h.editorCategory(editorEmiten, false))
	r.Handle("POST /api/migrasi/editor/store_emiten", h.editorStore(editorEmiten))
	r.Handle("GET /api/migrasi/editor/bursa", h.editorCategory(editorBursa, false))
	r.Handle("POST /api/migrasi/editor/store_bursa", h.editorStore(editorBursa))
	r.Handle("GET /api/migrasi/editor/kolom", h.editorCategory(editorKolom, false))
	r.Handle("POST /api/migrasi/editor/store_kolom", h.editorStore(editorKolom))
}

func editorInput(r *http.Request, key string) (httpx.Input, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	for k, v := range in {
		if v == "" {
			in[k] = nil
		}
	}
	if key != "" {
		if err := in.Require(key); err != nil {
			return nil, err
		}
		if in.Int(key) <= 0 {
			return nil, httpx.Fail(400, key+" tidak valid")
		}
	}
	return in, nil
}

func editorReply(w http.ResponseWriter, data any) error {
	out := httpx.M{"status": true, "responses": 200}
	if data != nil {
		out["data"] = data
	}
	return httpx.JSON(w, 200, out)
}

func (h *Handler) editorList(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Editors(r.Context())
	if err != nil {
		return err
	}
	return editorReply(w, data)
}

func (h *Handler) editorSave(update bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		key := ""
		if update {
			key = "id_editor"
		}
		in, err := editorInput(r, key)
		if err != nil {
			return err
		}
		id := 0
		if update {
			id = in.Int(key)
		}
		if (!update || in.Has("username")) && strings.TrimSpace(in.Str("username")) == "" {
			return httpx.Fail(400, "username wajib diisi")
		}
		out, err := h.svc.RegisterEditor(r.Context(), id, in.Pick(map[string]string{"nama": "nama", "username": "username", "password": "password", "statusaktif": "statusaktif"}))
		if err != nil {
			return err
		}
		return httpx.JSON(w, 200, out)
	}
}

func (h *Handler) editorActive(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "id_editor")
	if err != nil {
		return err
	}
	if err := in.Require("statusaktif"); err != nil {
		return err
	}
	if _, err := h.svc.SaveEditor(r.Context(), in.Int("id_editor"), in.Pick(map[string]string{"statusaktif": "statusaktif"})); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) editorStatus(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "id_berita")
	if err != nil {
		return err
	}
	if err := in.Require("status"); err != nil {
		return err
	}
	if err := h.svc.SetEditorArticleStatus(r.Context(), in.Int("id_berita"), in["status"]); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) editorEdit(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "id_editor")
	if err != nil {
		return err
	}
	data, err := h.svc.Editor(r.Context(), in.Int("id_editor"))
	if err != nil {
		return err
	}
	out := httpx.M{"status": 200, "response": true}
	if data != nil {
		out["data"] = data
	}
	return httpx.JSON(w, 200, out)
}

func (h *Handler) editorDelete(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "id_editor")
	if err != nil {
		return err
	}
	if err := h.svc.DeleteEditor(r.Context(), in.Int("id_editor")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) editorIndex(admin bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := editorInput(r, "id_editor")
		if err != nil {
			return err
		}
		data, err := h.svc.ArticlesByEditor(r.Context(), in.Int("id_editor"), admin)
		if err != nil {
			return err
		}
		editorDates(data)
		if admin {
			return httpx.JSON(w, 200, httpx.M{"status": 200, "response": true, "data": data})
		}
		return editorReply(w, data)
	}
}

func (h *Handler) editorCategory(category int, admin bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.EditorCategory(r.Context(), category, admin)
		if err != nil {
			return err
		}
		if admin || category != editorSuara {
			editorDates(data)
		}
		return editorReply(w, data)
	}
}

func (h *Handler) editorGallery(admin bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		creator, article := 0, 0
		if r.PathValue("id") != "" {
			id := httpx.ParamInt(r, "id")
			if id <= 0 {
				return httpx.Fail(400, "id tidak valid")
			}
			if admin {
				article = id
			} else {
				creator = id
			}
		}
		data, err := h.svc.EditorGallery(r.Context(), creator, article)
		if err != nil {
			return err
		}
		return editorReply(w, data)
	}
}

func (h *Handler) editorImage(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "")
	if err != nil {
		return err
	}
	fields := in.Pick(map[string]string{"nama_gambar": "nama_gambar", "image_desc": "image_desc", "file_size": "file_size", "created_by": "created_by"})
	fields["image_status"] = 34
	if err := h.svc.AddEditorPhoto(r.Context(), fields); err != nil {
		return err
	}
	return editorReply(w, nil)
}

func (h *Handler) editorDeletePhoto(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	if id <= 0 {
		return httpx.Fail(400, "id tidak valid")
	}
	if err := h.svc.DeleteEditorPhoto(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func editorArticleInput(in httpx.Input) editorArticle {
	a := editorArticle{fields: in.Pick(map[string]string{"judul": "judul", "ringkasan": "ringkasan", "lengkap": "lengkap", "tanggal_manual": "tanggal_manual", "foto": "foto", "image_no": "image_no"})}
	if in["komentar"] != false {
		a.comment = in.Str("komentar")
	}
	return a
}

func (h *Handler) editorStore(category int) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := editorInput(r, "")
		if err != nil {
			return err
		}
		a := editorArticleInput(in)
		if in.Has("created_by") {
			a.fields["created_by"] = in["created_by"]
		}
		switch category {
		case 0:
			for k, v := range in.Pick(map[string]string{"category_id": "category", "id_sub": "sub_category", "id_sektor": "sektor", "free": "free"}) {
				a.fields[k] = v
			}
		case editorSuara:
			a.investor = in.Pick(map[string]string{"email": "email", "no_telp": "no_telp"})
		case editorKolom:
			a.comment = "" // komentar tidak termasuk request.only lama
		}
		id, err := h.svc.CreateEditorArticle(r.Context(), category, a)
		if err != nil {
			return err
		}
		if category == 0 {
			return editorReply(w, id)
		}
		return editorReply(w, nil)
	}
}

func (h *Handler) editorVoice(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	data, err := h.svc.EditorVoice(r.Context(), id)
	if err != nil {
		return err
	}
	if data == nil {
		return editorReply(w, nil)
	}
	data["id_berita"] = id
	return editorReply(w, data)
}

func (h *Handler) editorUpdateVoice(w http.ResponseWriter, r *http.Request) error {
	in, err := editorInput(r, "id_berita")
	if err != nil {
		return err
	}
	a := editorArticleInput(in)
	if in.Has("nama_alias") {
		alias := in.Str("nama_alias")
		a.alias = &alias
	}
	a.investorID = in.Int("id_investor")
	if in.Str("id_investor") != "" && a.investorID <= 0 {
		return httpx.Fail(400, "id_investor tidak valid")
	}
	a.investor = in.Pick(map[string]string{"email": "email", "no_telp": "no_telp"})
	if err := h.svc.UpdateEditorVoice(r.Context(), in.Int("id_berita"), a); err != nil {
		return err
	}
	return editorReply(w, nil)
}
