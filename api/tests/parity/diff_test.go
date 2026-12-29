package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func parse(t *testing.T, text string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return v
}

func TestCompare(t *testing.T) {
	r := rules{Ignore: []string{"data.*.id", "acak"}, Unordered: []string{"data"}}
	for _, c := range []struct{ name, old, new, want string }{
		{"urutan key", `{"a":1,"b":2}`, `{"b":2,"a":1}`, ""},
		{"key hilang sama dengan null", `{"a":1,"b":null}`, `{"a":1,"c":null}`, ""},
		{"key hilang yang berisi", `{"a":1}`, `{}`, `a: lama=1 baru=null`},
		{"key tambahan", `{}`, `{"a":0}`, `a: lama=null baru=0`},
		{"angka", `1`, `1.0`, ""},
		{"angka dan teks", `{"a":1}`, `{"a":"1"}`, `a: lama=1 baru="1"`},
		{"boolean dan angka", `{"a":true}`, `{"a":1}`, `a: lama=true baru=1`},
		{"array kosong dan null", `{"a":[]}`, `{"a":null}`, `a: lama=[] baru=null`},
		{"objek kosong dan array", `{"a":{}}`, `{"a":[]}`, `a: lama={} baru=[]`},
		{"teks kosong dan null", `{"a":""}`, `{"a":null}`, `a: lama="" baru=null`},
		{"huruf besar", `{"a":"YES"}`, `{"a":"yes"}`, `a: lama="YES" baru="yes"`},
		{"waktu dekat", `{"a":"2026-01-02T03:04:05.000Z"}`, `{"a":"2026-01-02T03:04:14.900Z"}`, ""},
		{"waktu jauh", `{"a":"2026-01-02T03:04:05.000Z"}`, `{"a":"2026-01-02T03:04:45.000Z"}`, "a: lama="},
		{"waktu geser 7 jam", `{"a":"2026-01-02 03:04:05"}`, `{"a":"2026-01-02 10:04:05"}`, "a: lama="},
		{"bentuk waktu berbeda", `{"a":"2026-01-02 03:04:05"}`, `{"a":"2026-01-02T03:04:05Z"}`, "a: lama="},
		{"tanggal berbeda sehari", `{"a":"2026-01-02"}`, `{"a":"2026-01-03"}`, "a: lama="},
		{"diabaikan", `{"acak":1,"data":[{"id":1,"v":2}]}`, `{"acak":9,"data":[{"id":7,"v":2}]}`, ""},
		{"id di luar data tetap dibandingkan", `{"id":1}`, `{"id":2}`, "id: lama=1 baru=2"},
		{"urutan acak", `{"data":[{"v":1},{"v":2},{"v":2}]}`, `{"data":[{"v":2},{"v":1},{"v":2}]}`, ""},
		{"urutan acak, isi beda", `{"data":[{"v":1},{"v":2},{"v":2}]}`, `{"data":[{"v":2},{"v":1},{"v":1}]}`, "data.0.v: lama=2 baru=1"},
		{"urutan acak, waktu dekat", `{"data":[{"t":"2026-01-02 03:04:05"},{"v":1}]}`, `{"data":[{"v":1},{"t":"2026-01-02 03:04:06"}]}`, ""},
		{"urutan tetap", `{"x":[1,2]}`, `{"x":[2,1]}`, "x.0: lama=1 baru=2"},
		{"jumlah berbeda", `{"x":[1,2]}`, `{"x":[1]}`, "x (jumlah): lama=2 baru=1"},
		{"jumlah berbeda pada urutan acak", `{"data":[1,1]}`, `{"data":[1]}`, "data (jumlah): lama=2 baru=1"},
		{"body teks", `"a"`, `"b"`, `$: lama="a" baru="b"`},
	} {
		var got []string
		for _, d := range r.compare("$", parse(t, c.old), parse(t, c.new)) {
			got = append(got, d.text("lama"))
		}
		text := strings.Join(got, "\n")
		if (c.want == "") != (text == "") || !strings.Contains(text, c.want) {
			t.Errorf("%s: dapat %q, harapan %q", c.name, text, c.want)
		}
	}
}

func TestFind(t *testing.T) {
	v := parse(t, `{"data":[{"password":null},{"x":1},{"password":"a"}]}`)
	if got := strings.Join(find("$", v, "data.*.password"), " "); got != "data.0.password data.2.password" {
		t.Errorf("dapat %q", got)
	}
}

// Data pribadi tidak boleh sampai ke layar, sedalam apa pun letaknya.
func TestMask(t *testing.T) {
	v := parse(t, `{"data":{"user":[{"nama":"Budi","PASSWORD":"rahasia","email":null,"kelas":"II"}]},
		"passworddec":"rahasia","link":"https://x/ganti?verification=rahasia==&key=UID1","message":"select * from x where p='rahasia' - ER_PARSE_ERROR: near 'rahasia'"}`)
	got := clip(mask("", v), 2000)
	for _, leak := range []string{"Budi", "rahasia"} {
		if strings.Contains(got, leak) {
			t.Errorf("%s bocor: %s", leak, got)
		}
	}
	for _, keep := range []string{`"email":null`, `"kelas":"II"`, "ER_PARSE_ERROR", "&key=UID1"} {
		if !strings.Contains(got, keep) {
			t.Errorf("%s hilang: %s", keep, got)
		}
	}
	if got := show("tabel peserta.+.0.password", "rahasia"); got != `"***"` {
		t.Errorf("dapat %s", got)
	}
	if got := show("data.password.0", "rahasia"); got != `"***"` {
		t.Errorf("dapat %s", got)
	}
}
