package konten

import (
	"errors"
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
)

var kolomVideo = map[string]string{
	"nama_video": "nama_video", "banner": "banner", "title": "title", "type": "type", "jenis": "jenis",
}

func (h *Handler) videoAktif(w http.ResponseWriter, r *http.Request) error {
	data := []httpx.M{}
	for _, halaman := range []struct{ judul, tipe string }{{"Internal", "internal"}, {"Eksternal", "eksternal"}} {
		video, err := h.svc.VideoAktif(r.Context(), halaman.tipe, r.PathValue("id"))
		if err != nil {
			return writeFailure(w, r, err, httpx.M{"response": 201, "data": httpx.M{}})
		}
		data = append(data, httpx.M{"page": halaman.judul, "data": video})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": data})
}

func (h *Handler) listVideo(w http.ResponseWriter, r *http.Request) error {
	page, err := h.svc.ListVideo(r.Context(), httpx.ParamInt(r, "page"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, page)
}

func (h *Handler) updateStatusVideo(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelVideo, in["id"], in.Pick(map[string]string{"status": "status"}))
	return writeNone(w, err)
}

func (h *Handler) storeVideo(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values := in.Pick(kolomVideo)
	values["status"], values["tanggal"] = "YES", time.Now()
	_, err := h.svc.Insert(r.Context(), TabelVideo, values)
	return writeNone(w, err)
}

func (h *Handler) updateVideo(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values, err := pickUpdate(in, kolomVideo)
	if err != nil {
		return err
	}
	_, err = h.svc.Update(r.Context(), TabelVideo, in["id"], values)
	return writeNone(w, err)
}

func (h *Handler) deleteVideo(w http.ResponseWriter, r *http.Request) error {
	n, err := h.svc.Delete(r.Context(), TabelVideo, r.PathValue("id"))
	return writeCount(w, n, err)
}

// Floating video

var kolomFloatingVideo = map[string]string{"judul": "judul", "link": "link", "status": "status"}

func (h *Handler) floatingVideoAktif(w http.ResponseWriter, r *http.Request) error {
	setting, err := wajibAda(h.svc.Find(r.Context(), TabelFloatingSetting, idTunggal))
	if err != nil {
		return err
	}
	link, err := h.svc.ListLinkFloatingAktif(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"autoplay": setting["autoplay"], "mute": setting["mute"], "video": link})
}

func (h *Handler) listFloatingVideo(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListFloatingVideo(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "count": len(data), "data": data})
}

func (h *Handler) showFloatingVideo(w http.ResponseWriter, r *http.Request) error {
	data, err := wajibAda(h.svc.Find(r.Context(), TabelFloatingVideo, r.PathValue("id")))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "data": data})
}

func (h *Handler) storeFloatingVideo(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	baru, err := h.svc.StoreFloatingVideo(r.Context(), in.Pick(kolomFloatingVideo))
	if err != nil {
		return err
	}
	if !baru {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 400, "message": "Video Exist"})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200})
}

func (h *Handler) updateFloatingVideo(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values, err := pickUpdate(in, kolomFloatingVideo)
	if err != nil {
		return err
	}
	err = h.svc.UpdateFloatingVideo(r.Context(), r.PathValue("id"), values)
	if errors.Is(err, ErrBukanYoutube) {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 400, "message": "Link YouTube tidak dikenal"})
	}
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200})
}

func (h *Handler) deleteFloatingVideo(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if _, err := h.svc.Delete(r.Context(), TabelFloatingVideo, id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "id": id})
}

func (h *Handler) updateFloatingSetting(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values, err := pickUpdate(in, map[string]string{"autoplay": "autoplay", "mute": "mute"})
	if err != nil {
		return err
	}
	if _, err := h.svc.Update(r.Context(), TabelFloatingSetting, idTunggal, values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200})
}
