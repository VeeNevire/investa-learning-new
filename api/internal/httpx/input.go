package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Input adalah gabungan query string dan body (form, multipart, atau JSON),
// seperti request.all() di API lama. Body menang atas query string.
//
// Tiga keadaan harus dibedakan, karena API lama memperlakukannya berbeda:
// kunci tidak dikirim (tidak ada di map), dikirim kosong di body (nil), dan berisi.
type Input map[string]any

func ReadInput(r *http.Request) (Input, error) {
	in := Input{}
	query, err := parseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, Fail(http.StatusBadRequest, "Query string tidak valid")
	}
	for k, v := range query {
		in[k] = v[len(v)-1]
	}

	var form url.Values
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch contentType {
	case "application/json":
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		body := map[string]any{}
		if err := dec.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			return nil, Fail(http.StatusBadRequest, "Body JSON tidak valid")
		}
		for k, v := range body {
			in.set(k, v)
		}
	case "application/x-www-form-urlencoded":
		body, err := io.ReadAll(r.Body)
		if err == nil {
			form, err = parseQuery(string(body))
		}
		if err != nil {
			return nil, Fail(http.StatusBadRequest, "Body form tidak valid")
		}
	case "multipart/form-data":
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			return nil, Fail(http.StatusBadRequest, "Body form tidak valid")
		}
		defer r.MultipartForm.RemoveAll()
		form = r.MultipartForm.Value
	}
	for k, v := range form {
		in.set(k, v[len(v)-1])
	}
	return in, nil
}

func (in Input) set(key string, value any) {
	if value == "" {
		value = nil
	}
	in[key] = value
}

// parseQuery menerima ";" apa adanya; url.ParseQuery menolaknya.
func parseQuery(s string) (url.Values, error) {
	return url.ParseQuery(strings.ReplaceAll(s, ";", "%3B"))
}

// Has melaporkan apakah klien mengirim kunci itu, walaupun kosong.
func (in Input) Has(key string) bool {
	_, ok := in[key]
	return ok
}

// Str mengembalikan nilai sebagai teks; tidak dikirim atau kosong menjadi "".
func (in Input) Str(key string) string {
	switch v := in[key].(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// Int mengembalikan nilai sebagai angka; selain angka menjadi 0.
func (in Input) Int(key string) int {
	n, _ := strconv.Atoi(in.Str(key))
	return n
}

// Pick menyalin input menjadi nilai kolom untuk INSERT atau UPDATE. cols memetakan
// nama kolom ke kunci input. Kunci yang tidak dikirim klien dilewati, sehingga
// kolomnya tidak ikut diubah; yang dikirim kosong menjadi NULL.
func (in Input) Pick(cols map[string]string) map[string]any {
	out := map[string]any{}
	for col, key := range cols {
		if v, ok := in[key]; ok {
			out[col] = v
		}
	}
	return out
}

// Require mengembalikan error 400 jika salah satu kunci tidak dikirim.
func (in Input) Require(keys ...string) error {
	for _, k := range keys {
		if !in.Has(k) {
			return Fail(http.StatusBadRequest, "Input "+k+" wajib dikirim")
		}
	}
	return nil
}

// ID membaca kunci angka sebuah baris yang akan diubah atau dihapus. Kosong, nol, atau bukan angka
// ditolak: MySQL menyamakan 'abc' dengan 0 dan '12abc' dengan 12.
func ID(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, Fail(http.StatusBadRequest, "ID tidak valid")
	}
	return n, nil
}

// ParamInt membaca parameter URL sebagai angka; selain angka menjadi 0.
func ParamInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}
