package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// M adalah objek JSON bebas.
type M = map[string]any

// Error adalah kegagalan yang pesannya boleh dilihat klien.
type Error struct {
	Status  int
	Message string
}

func (e Error) Error() string { return e.Message }

func Fail(status int, message string) error {
	return Error{Status: status, Message: message}
}

func JSON(w http.ResponseWriter, status int, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
	return nil
}

// NoContent menjawab 204 tanpa body, seperti API lama saat controller tidak mengembalikan apa pun.
func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var e Error
	if !errors.As(err, &e) {
		slog.Error("request gagal", "method", r.Method, "path", r.URL.Path, "err", err)
		e = Error{Status: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	JSON(w, e.Status, M{"status": e.Status, "message": e.Message})
}
