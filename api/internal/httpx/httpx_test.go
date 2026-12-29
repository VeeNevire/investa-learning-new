package httpx

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestRouterIkutKelonggaranRouterLama(t *testing.T) {
	r := NewRouter()
	r.Handle("GET /api/Del-Detail/{uid}/listAdmin", func(w http.ResponseWriter, req *http.Request) error {
		return JSON(w, 200, M{"uid": req.PathValue("uid")})
	})
	for path, want := range map[string]string{
		"/api/Del-Detail/UID12/listAdmin":     `{"uid":"UID12"}`,
		"/API/del-detail/UID12/LISTADMIN/":    `{"uid":"UID12"}`,
		"/api/del-detail/A%2Fb%20C/listadmin": `{"uid":"A/b C"}`,
		"/api/tidak-ada":                      `{"message":"Route tidak ditemukan","status":404}`,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if got := strings.TrimSpace(w.Body.String()); got != want {
			t.Errorf("%s: dapat %s, harusnya %s", path, got, want)
		}
	}
}

func TestID(t *testing.T) {
	for value, sah := range map[string]bool{"7": true, "": false, "0": false, "-1": false, "abc": false, "12abc": false, " ": false} {
		if n, err := ID(value); (err == nil) != sah || (n == 7) != sah {
			t.Errorf("%q: %d %v", value, n, err)
		}
	}
}

func TestReadInput(t *testing.T) {
	want := Input{"a": "1", "b": nil, "c": "x;y", "q": ""}
	form := httptest.NewRequest("POST", "/?a=0&q=", strings.NewReader("a=1&b=&c=x;y"))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	body := httptest.NewRequest("DELETE", "/?q=", strings.NewReader(`{"a":"1","b":"","c":"x;y"}`))
	body.Header.Set("Content-Type", "application/json; charset=utf-8")
	for _, r := range []*http.Request{form, body} {
		got, err := ReadInput(r)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("dapat %#v (%v), harusnya %#v", got, err, want)
		}
	}
	cols := want.Pick(map[string]string{"kolom_a": "a", "kolom_b": "b", "kolom_z": "z"})
	if !reflect.DeepEqual(cols, map[string]any{"kolom_a": "1", "kolom_b": nil}) {
		t.Errorf("Pick harus melewati kunci yang tidak dikirim: %#v", cols)
	}
}
