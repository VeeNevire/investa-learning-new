// Package httpx berisi pembantu kecil di atas net/http.
package httpx

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

const maxBody = 20 << 20 // sama dengan batas API lama

// HandlerFunc adalah handler net/http yang boleh mengembalikan error.
// Error dari Fail dikirim ke klien; error lain dicatat dan menjadi 500.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Router adalah http.ServeMux dengan dua kelonggaran router lama yang mungkin
// sudah dipakai klien: huruf besar-kecil di URL diabaikan, begitu juga garis
// miring di akhir. Nilai parameter tetap seperti yang dikirim klien.
type Router struct {
	mux *http.ServeMux
}

func NewRouter() *Router {
	rt := &Router{mux: http.NewServeMux()}
	rt.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, Fail(http.StatusNotFound, "Route tidak ditemukan"))
	})
	return rt
}

type pathKey struct{}

// Handle mendaftarkan pola gaya net/http, mis. "GET /api/migrasi/home/video/{id}".
func (rt *Router) Handle(pattern string, h HandlerFunc) {
	method, path, _ := strings.Cut(pattern, " ")
	segments := strings.Split(path, "/")
	params := map[int]string{}
	for i, s := range segments {
		if name, ok := strings.CutPrefix(s, "{"); ok {
			params[i] = strings.TrimSuffix(name, "}")
		} else {
			segments[i] = strings.ToLower(s)
		}
	}
	rt.mux.HandleFunc(method+" "+strings.Join(segments, "/"), func(w http.ResponseWriter, r *http.Request) {
		original := strings.Split(r.Context().Value(pathKey{}).(string), "/")
		for i, name := range params {
			if value, err := url.PathUnescape(original[i]); err == nil {
				r.SetPathValue(name, value)
			}
		}
		if err := h(w, r); err != nil {
			writeError(w, r, err)
		}
	})
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// API lama menerima POST ?_method=PATCH sebagai PATCH.
	if m := r.URL.Query().Get("_method"); m != "" && r.Method == http.MethodPost {
		r.Method = strings.ToUpper(m)
	}
	path := strings.TrimSuffix(r.URL.EscapedPath(), "/")
	r = r.WithContext(context.WithValue(r.Context(), pathKey{}, path))
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	u := *r.URL
	u.RawPath = strings.ToLower(path)
	u.Path, _ = url.PathUnescape(u.RawPath)
	r.URL = &u
	rt.mux.ServeHTTP(w, r)
}
