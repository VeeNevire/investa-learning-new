package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// rules menentukan bagian mana yang dilewati (Ignore) dan array mana yang urutannya acak (Unordered).
// Path ditulis dengan titik, "*" cocok dengan satu bagian: "data.*.id". "$" adalah seluruh body.
type rules struct {
	Ignore, Unordered []string
}

type difference struct {
	path     string
	old, new any
}

// text menulis perbedaan; label adalah sebutan sisi kiri: "lama", atau "harapan" untuk differs.
func (d difference) text(label string) string {
	return fmt.Sprintf("%s: %s=%s baru=%s", d.path, label, show(d.path, d.old), show(d.path, d.new))
}

// compare mengembalikan semua perbedaan a (lama) dan b (baru).
// Key yang hilang dianggap null, dan dua waktu yang selisihnya di bawah 10 detik dianggap sama.
func (r rules) compare(path string, a, b any) []difference {
	if matchAny(r.Ignore, path) {
		return nil
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			break
		}
		all := maps.Clone(x)
		maps.Copy(all, y)
		var out []difference
		for _, k := range sortedKeys(all) {
			out = append(out, r.compare(join(path, k), x[k], y[k])...)
		}
		return out
	case []any:
		y, ok := b.([]any)
		if !ok {
			break
		}
		var out []difference
		if len(x) != len(y) {
			out = append(out, difference{path + " (jumlah)", len(x), len(y)})
		}
		if matchAny(r.Unordered, path) {
			x, y = r.unmatched(path, x, y)
		}
		for i := range min(len(x), len(y)) {
			out = append(out, r.compare(join(path, strconv.Itoa(i)), x[i], y[i])...)
		}
		return out
	default:
		if a == b || sameNumber(a, b) || sameTime(a, b) {
			return nil
		}
	}
	return []difference{{path, a, b}}
}

// unmatched membuang elemen yang punya pasangan di sisi lain, tanpa melihat urutan.
func (r rules) unmatched(path string, a, b []any) (restA, restB []any) {
	elem := join(path, "0")
	seen := map[string]int{}
	for _, v := range b {
		seen[r.key(elem, v)]++
	}
	for _, v := range a {
		if k := r.key(elem, v); seen[k] > 0 {
			seen[k]--
		} else {
			restA = append(restA, v)
		}
	}
	for _, v := range b {
		if k := r.key(elem, v); seen[k] > 0 {
			seen[k]--
			restB = append(restB, v)
		}
	}
	// Sisanya mungkin hanya berbeda beberapa detik.
	// ponytail: O(n²), dibatasi 300 sisa; di atas itu perbedaannya memang nyata.
	if len(restA) > 300 || len(restB) > 300 {
		return restA, restB
	}
	restA = slices.DeleteFunc(restA, func(v any) bool {
		i := slices.IndexFunc(restB, func(w any) bool { return len(r.compare(elem, v, w)) == 0 })
		if i >= 0 {
			restB = slices.Delete(restB, i, i+1)
		}
		return i >= 0
	})
	return restA, restB
}

// key menulis nilai sebagai teks tanpa bagian yang diabaikan dan tanpa null, untuk mencari pasangan dengan cepat.
func (r rules) key(path string, v any) string {
	var strip func(path string, v any) any
	strip = func(path string, v any) any {
		if matchAny(r.Ignore, path) {
			return nil
		}
		switch x := v.(type) {
		case map[string]any:
			out := map[string]any{}
			for k, e := range x {
				if e = strip(join(path, k), e); e != nil {
					out[k] = e
				}
			}
			return out
		case []any:
			out := make([]any, len(x))
			for i, e := range x {
				out[i] = strip(join(path, strconv.Itoa(i)), e)
			}
			return out
		}
		return v
	}
	text, _ := json.Marshal(strip(path, v))
	return string(text)
}

func sameNumber(a, b any) bool {
	x, ok1 := a.(json.Number)
	y, ok2 := b.(json.Number)
	if !ok1 || !ok2 {
		return false
	}
	f, err1 := x.Float64()
	g, err2 := y.Float64()
	return err1 == nil && err2 == nil && f == g
}

// sameTime hanya berlaku jika kedua teks memakai bentuk yang sama: ISO, atau DATETIME MySQL.
func sameTime(a, b any) bool {
	x, ok1 := a.(string)
	y, ok2 := b.(string)
	if !ok1 || !ok2 {
		return false
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-1-2 15:4:5"} {
		t, err1 := time.Parse(layout, x)
		u, err2 := time.Parse(layout, y)
		if err1 == nil && err2 == nil {
			return t.Sub(u).Abs() < 30*time.Second
		}
	}
	return false
}

// find mengembalikan path nyata yang ada di v dan cocok dengan pola. Key bernilai null tetap dihitung ada.
func find(path string, v any, pattern string) []string {
	if match(pattern, path) {
		return []string{path}
	}
	var out []string
	switch x := v.(type) {
	case map[string]any:
		for _, k := range sortedKeys(x) {
			out = append(out, find(join(path, k), x[k], pattern)...)
		}
	case []any:
		for i, e := range x {
			out = append(out, find(join(path, strconv.Itoa(i)), e, pattern)...)
		}
	}
	return out
}

func matchAny(patterns []string, path string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool { return match(p, path) })
}

func match(pattern, path string) bool {
	return slices.EqualFunc(strings.Split(pattern, "."), strings.Split(path, "."), func(p, s string) bool {
		return p == "*" || p == s
	})
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func join(path, key string) string {
	if path == "$" {
		return key
	}
	return path + "." + key
}

var (
	secret   = regexp.MustCompile(`(?i)pass|verification|token|^sql`)
	personal = regexp.MustCompile(`(?i)email|telp|telepon|alamat|lahir|^(nama|namag|nama_peserta|userid|username|userg|noinduk)$`)
	sqlError = regexp.MustCompile(`ER_[A-Z_]+`)
	inURL    = regexp.MustCompile(`(?i)((?:pass|verification|token)\w*=)[^&\s"]+`)
)

// mask menyamarkan nilai rahasia dan data pribadi. Null tetap terlihat karena berguna untuk mencari bug.
func mask(key string, v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			out[k] = mask(k, e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = mask(key, e)
		}
		return out
	}
	if secret.MatchString(key) {
		return "***"
	}
	if s, ok := v.(string); ok {
		if personal.MatchString(key) {
			return fmt.Sprintf("***%d huruf***", utf8.RuneCountInString(s))
		}
		if code := sqlError.FindString(s); code != "" { // pesan lengkapnya memuat query beserta nilainya
			return "..." + code + "..."
		}
		return inURL.ReplaceAllString(s, "$1***")
	}
	return v
}

// show menulis nilai secara ringkas untuk dicetak. Key diambil dari bagian path terakhir yang bukan angka.
func show(path string, v any) string {
	parts := strings.Split(path, ".")
	key := parts[len(parts)-1]
	for i := len(parts) - 1; i > 0 && strings.Trim(key, "0123456789") == ""; i-- {
		key = parts[i-1]
	}
	return clip(mask(key, v), 160)
}

func clip(v any, limit int) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	text := []rune(strings.TrimSpace(b.String()))
	if len(text) > limit {
		return string(text[:limit]) + fmt.Sprintf("... (%d huruf)", len(text))
	}
	return string(text)
}
