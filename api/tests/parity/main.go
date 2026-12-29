// Perintah parity mengirim request yang sama ke API lama (AdonisJS) dan API Go, lalu membandingkan
// respons dan perubahan isi database. Cara pakai dan format kasus ada di README.md.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

type testCase struct {
	Name         string              `json:"name"`
	Method       string              `json:"method"`
	Path         string              `json:"path"`
	Setup        []string            `json:"setup"`
	Vars         map[string]string   `json:"vars"`
	Headers      map[string]string   `json:"headers"`
	Query        map[string]any      `json:"query"`
	Form         map[string]any      `json:"form"`
	JSON         any                 `json:"json"`
	Raw          string              `json:"raw"`
	Ignore       []string            `json:"ignore"`
	Removed      []string            `json:"removed"`
	Unordered    []string            `json:"unordered"`
	CheckHeaders []string            `json:"check_headers"`
	Tables       map[string][]string `json:"tables"`
	Save         map[string]string   `json:"save"`
	Keep         bool                `json:"keep"`
	Differs      *differs            `json:"differs"`
}

// differs berisi respons Go yang diharapkan jika sengaja berbeda dari API lama.
type differs struct {
	Reason string         `json:"reason"`
	Status int            `json:"status"`
	Body   any            `json:"body"`
	Writes map[string]int `json:"writes"` // jumlah baris yang berubah, untuk tabel yang juga sengaja berbeda
}

// batasKasus menghentikan runner jika satu kasus macet, misalnya karena penulisan disk tertahan.
const batasKasus = 3 * time.Minute

func main() {
	// Kedua API harus ikut mati walaupun proses ini atau "go run" dimatikan paksa.
	// Sinyal itu terikat ke thread yang membuat proses anak, jadi goroutine ini tidak boleh pindah thread.
	runtime.LockOSThread()
	syscall.RawSyscall(syscall.SYS_PRCTL, syscall.PR_SET_PDEATHSIG, uintptr(syscall.SIGTERM), 0)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	failed, err := run(ctx)
	stop()
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "parity:", err)
		os.Exit(2)
	case failed > 0:
		os.Exit(1)
	}
}

func run(ctx context.Context) (failed int, err error) {
	module := flag.String("module", "", "nama modul: cases/<modul>.json, database old_<modul> dan new_<modul>")
	reset := flag.Bool("reset", false, "isi ulang pasangan database")
	filter := flag.String("run", "", "regex nama kasus")
	oldOnly := flag.Bool("old-only", false, "jalankan API lama saja dan cetak responsnya")
	self := flag.Bool("self", false, "bandingkan API lama dengan dirinya sendiri, untuk memeriksa file kasus")
	ref := flag.Bool("ref", false, "pakai database ref (data penuh, hanya baca) untuk membandingkan kecepatan")
	flag.Parse()

	cases, err := loadCases(*module, *filter)
	if err != nil {
		return 0, err
	}
	tmp, err := os.MkdirTemp("", "parity-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)

	oldDB, newDB := "old_"+*module, "new_"+*module
	if *ref {
		oldDB, newDB = "ref", "ref"
	} else {
		admin := openDB("")
		defer admin.Close()
		lock, err := admin.Conn(ctx)
		if err != nil {
			return 0, err
		}
		defer lock.Close()
		if err := prepare(ctx, lock, *module, *reset); err != nil {
			return 0, err
		}
	}

	key := randomHex(16)
	apis := []*api{{label: "lama", side: side{name: oldDB, db: openDB(oldDB)}, launch: oldServer(tmp, oldDB, key), proof: stubProof}}
	switch {
	case *oldOnly:
	case *self:
		apis = append(apis, &api{label: "baru", side: side{name: newDB, db: openDB(newDB)}, launch: oldServer(tmp, newDB, key), proof: stubProof})
	default:
		if err := buildGo(ctx, tmp); err != nil {
			return 0, err
		}
		mail, err := newMailbox(filepath.Join(tmp, "smtp.pem"))
		if err != nil {
			return 0, err
		}
		apis = append(apis, &api{label: "baru", side: side{name: newDB, db: openDB(newDB)}, launch: goServer(tmp, newDB, key, mail), mail: mail})
	}
	for _, a := range apis {
		defer a.db.Close()
		a.vars = map[string]string{}
		if !*ref {
			if err := a.heal(ctx); err != nil {
				return 0, err
			}
			a.last = a.clean
		}
		if err := a.start(ctx); err != nil {
			return 0, err
		}
		defer a.stop()
	}

	ran, total := 0, make([]time.Duration, 2)
	for _, c := range cases {
		if *self { // API lama memang masih mengirim semuanya
			c.Ignore, c.Removed, c.Differs = append(c.Ignore, c.Removed...), nil, nil
		}
		if *ref && (c.Keep || len(c.Tables)+len(c.Setup) > 0) {
			continue
		}
		caseCtx, cancel := context.WithTimeout(ctx, batasKasus)
		out, err := runCase(caseCtx, c, apis, *ref)
		macet := caseCtx.Err() != nil && ctx.Err() == nil
		cancel()
		if macet {
			return failed, fmt.Errorf("kasus %q macet lebih dari %s, runner berhenti (%d kasus sebelumnya sudah dicetak)", c.Name, batasKasus, ran)
		}
		if ctx.Err() != nil {
			return failed, errors.New("dihentikan")
		}
		if err != nil {
			out.problems = append(out.problems, err.Error())
		}
		ran++
		if len(out.problems) > 0 {
			failed++
		}
		for i := range out.took {
			total[i] += out.took[i]
		}
		out.print(c, *oldOnly)
	}
	fmt.Printf("\n%d kasus: %d lulus, %d gagal. Total waktu respons: lama %s", ran, ran-failed, failed, ms(total[0]))
	if !*oldOnly {
		fmt.Printf(", baru %s", ms(total[1]))
	}
	fmt.Println()
	return failed, nil
}

func loadCases(module, filter string) ([]testCase, error) {
	if !regexp.MustCompile(`^[a-z0-9_]+$`).MatchString(module) {
		return nil, errors.New("pemakaian: go run ./tests/parity -module <modul> [-reset] [-run regex] [-old-only | -self] [-ref]")
	}
	want, err := regexp.Compile(filter)
	if err != nil {
		return nil, err
	}
	path := filepath.Join("tests/parity/cases", module+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w (jalankan dari folder api-investalearning-go)", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // salah ketik nama kolom tidak boleh membuat pemeriksaan hilang diam-diam
	dec.UseNumber()
	var all, out []testCase
	if err := dec.Decode(&all); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, c := range all {
		if c.Name == "" || !strings.HasPrefix(c.Path, "/") {
			return nil, fmt.Errorf("%s: kasus %q butuh name dan path", path, c.Name)
		}
		for _, q := range c.Setup {
			if !setupTable.MatchString(q) {
				return nil, fmt.Errorf("%s: kasus %q: setup harus diawali UPDATE, INSERT INTO, atau DELETE FROM satu tabel", path, c.Name)
			}
		}
		if d := c.Differs; d != nil && (d.Reason == "" || d.Status == 0) {
			return nil, fmt.Errorf("%s: kasus %q: differs butuh reason dan status", path, c.Name)
		}
		if want.MatchString(c.Name) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: tidak ada kasus yang cocok", path)
	}
	return out, nil
}

// outcome adalah hasil satu kasus.
type outcome struct {
	problems, notes []string
	took            []time.Duration
	old             response
}

func (o outcome) print(c testCase, oldOnly bool) {
	verdict := "LULUS"
	if len(o.problems) > 0 {
		verdict = "GAGAL"
	}
	times := ""
	for i, t := range o.took {
		times += fmt.Sprintf("  %s %7s", []string{"lama", "baru"}[i], ms(t))
	}
	fmt.Printf("%s%s  %s\n", verdict, times, c.Name)
	for i, p := range o.problems {
		if i == 20 {
			fmt.Printf("       ... dan %d perbedaan lain\n", len(o.problems)-i)
			break
		}
		fmt.Println("       " + p)
	}
	for _, n := range o.notes {
		fmt.Println("       # " + n)
	}
	if oldOnly {
		fmt.Printf("       %d %s %s\n", o.old.status, o.old.contentType, clip(mask("", o.old.body), 1500))
	}
}

func runCase(ctx context.Context, c testCase, apis []*api, ref bool) (out outcome, err error) {
	for _, a := range apis {
		if err := execAll(ctx, a.db, c.Setup...); err != nil {
			return out, fmt.Errorf("setup: %w", err)
		}
		for names, query := range c.Vars {
			if err := a.lookup(ctx, names, a.expand(query), a.vars); err != nil {
				return out, err
			}
		}
	}
	for name, v := range apis[0].vars {
		if w := apis[len(apis)-1].vars[name]; v != w {
			out.notes = append(out.notes, "variabel "+name+" berbeda di kedua database, mungkin query vars kurang ORDER BY")
		}
	}
	responses := make([]response, len(apis))
	for i, a := range apis {
		if ref {
			a.send(ctx, c) // yang diukur adalah request kedua, setelah cache database hangat untuk keduanya
		}
		responses[i] = a.send(ctx, c)
		out.took = append(out.took, responses[i].took)
		out.notes = append(out.notes, a.logSince(responses[i])...)
		if a.dead() {
			out.problems = append(out.problems, "API "+a.label+" mati saat menjawab kasus ini, lalu dijalankan ulang")
			if err := a.start(ctx); err != nil {
				return out, err
			}
		}
		for name, path := range c.Save {
			a.vars[name] = responses[i].text(path)
			if a.vars[name] == "" && a.mail != nil { // sengaja tidak dikirim lagi di respons, hanya lewat email
				a.vars[name] = a.mail.param(path[strings.LastIndex(path, ".")+1:])
			}
		}
	}
	out.old = responses[0]
	if len(apis) == 2 {
		problems, notes := compareResponses(c, responses[0], responses[1])
		out.problems, out.notes = append(out.problems, problems...), append(out.notes, notes...)
	} else if out.old.err != nil {
		out.problems = append(out.problems, out.old.err.Error())
	}
	if ref {
		return out, nil
	}
	problems, notes, err := compareTables(ctx, c, apis)
	out.problems, out.notes = append(out.problems, problems...), append(out.notes, notes...)
	return out, err
}

func compareResponses(c testCase, old, new response) (problems, notes []string) {
	if new.err != nil {
		return []string{"API baru: " + new.err.Error()}, nil
	}
	report := func(label string, diffs []difference) {
		for _, d := range diffs {
			problems = append(problems, d.text(label))
		}
	}
	for _, p := range c.Removed {
		for _, found := range find("$", new.body, p) {
			problems = append(problems, found+": masih dikirim API baru, seharusnya dihapus")
		}
	}
	r := rules{Ignore: append(slices.Clone(c.Ignore), c.Removed...), Unordered: c.Unordered}

	if c.Differs != nil {
		report("harapan", r.compare("HTTP status", number(c.Differs.Status), number(new.status)))
		report("harapan", r.compare("$", c.Differs.Body, new.body))
		return problems, append(notes, "sengaja berbeda: "+c.Differs.Reason)
	}
	if old.err != nil {
		return append(problems, "API lama: "+old.err.Error()), notes
	}
	report("lama", r.compare("HTTP status", number(old.status), number(new.status)))
	if old.isAdonisError() {
		return problems, append(notes, "galat bawaan Adonis, hanya status HTTP yang dibandingkan: "+show("message", old.message()))
	}
	for _, p := range c.Removed {
		if len(find("$", old.body, p)) == 0 {
			problems = append(problems, "removed "+p+": tidak ada di respons API lama, periksa ejaan atau datanya")
		}
	}
	if !hasData(old.body) {
		notes = append(notes, "respons lama tanpa data")
	}
	report("lama", r.compare("Content-Type", old.contentType, new.contentType))
	for _, h := range c.CheckHeaders {
		report("lama", r.compare("header "+h, old.header.Get(h), new.header.Get(h)))
	}
	report("lama", r.compare("$", old.body, new.body))
	return problems, notes
}

// compareTables membandingkan baris yang berubah di setiap tabel yang ditulis salah satu API,
// lalu mengembalikan isinya supaya kasus berikutnya mulai dari data yang sama.
func compareTables(ctx context.Context, c testCase, apis []*api) (problems, notes []string, err error) {
	touched := map[string]bool{}
	for t := range c.Tables {
		touched[t] = true
	}
	// UPDATE ... JOIN (SELECT ... GROUP BY) tidak menaikkan hitungan penulisan MySQL, jadi tabel setup selalu diperiksa.
	for _, q := range c.Setup {
		touched[setupTable.FindStringSubmatch(q)[1]] = true
	}
	for _, a := range apis {
		tables, err := a.settle(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, t := range tables {
			touched[t] = true
		}
	}
	known := []map[string]map[string]any{{}, {}} // perubahan per tabel, dipakai lagi saat memulihkan
	for _, t := range sortedKeys(touched) {
		changed := make([]map[string]any, len(apis))
		for i, a := range apis {
			if changed[i], err = a.changes(ctx, t); err != nil {
				return nil, nil, err
			}
			known[i][t] = changed[i]
			notes = append(notes, fmt.Sprintf("tabel %s (%s): %s", t, a.label, summary(changed[i])))
		}
		if _, declared := c.Tables[t]; declared && rowCount(changed[0]) == 0 {
			problems = append(problems, "tabel "+t+": ada di tables, tetapi API lama tidak mengubahnya")
		}
		if len(apis) < 2 {
			continue
		}
		if c.Differs != nil {
			if want, ok := c.Differs.Writes[t]; ok {
				if got := rowCount(changed[1]); got != want {
					problems = append(problems, fmt.Sprintf("tabel %s: harapan %d baris berubah, baru %d", t, want, got))
				}
				continue
			}
		}
		name := "tabel " + t
		r := rules{Unordered: []string{name + ".+", name + ".-"}}
		for _, col := range c.Tables[t] {
			r.Ignore = append(r.Ignore, name+".*.*."+col)
		}
		for _, d := range r.compare(name, changed[0], changed[1]) {
			problems = append(problems, d.text("lama"))
		}
	}
	if c.Keep {
		return problems, notes, nil
	}
	for i, a := range apis {
		tables, err := a.written(ctx, a.clean)
		if err == nil {
			for _, t := range tables {
				touched[t] = true
			}
			err = a.restore(ctx, sortedKeys(touched), known[i])
		}
		if err != nil {
			return problems, notes, err
		}
		a.last = maps.Clone(a.clean)
	}
	return problems, notes, nil
}

// hasData membedakan jawaban berisi dari jawaban kosong seperti {"status":200,"data":[]}.
func hasData(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case []any:
		return slices.ContainsFunc(x, hasData)
	case map[string]any:
		for k, e := range x {
			switch k {
			case "status", "response", "responses", "message", "total", "perPage", "page", "lastPage", "count":
				continue
			}
			if hasData(e) {
				return true
			}
		}
		return false
	}
	return v != ""
}

var setupTable = regexp.MustCompile(`(?i)^\s*(?:UPDATE|INSERT INTO|DELETE FROM)\s+(\w+)`)

func rowCount(changed map[string]any) int {
	return max(len(changed["+"].([]any)), len(changed["-"].([]any)))
}

func summary(changed map[string]any) string {
	return fmt.Sprintf("+%d -%d baris", len(changed["+"].([]any)), len(changed["-"].([]any)))
}

func number(n int) json.Number { return json.Number(fmt.Sprint(n)) }

func ms(d time.Duration) string { return fmt.Sprintf("%dms", d.Milliseconds()) }
