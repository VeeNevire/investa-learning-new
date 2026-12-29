package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	oldRoot   = "../../../backend/api-investalearning"
	stubProof = "[parity] email dialihkan ke jsonTransport" // ditulis stub.js setelah menguji dirinya
)

// api adalah satu server yang diuji beserta databasenya.
type api struct {
	side
	label  string
	launch func(port string) (*exec.Cmd, error)
	proof  string // baris log yang harus muncul sebelum request pertama boleh dikirim
	vars   map[string]string
	last   map[string]int64 // hitungan penulisan tabel setelah kasus sebelumnya
	mail   *mailbox         // penampung email API Go, nil untuk API lama

	url  string
	log  string
	cmd  *exec.Cmd
	done chan struct{} // tertutup saat prosesnya mati
}

// oldServer menjalankan API lama tanpa mengubah foldernya: env dari file sementara, email dan jaringan dijaga stub.js.
func oldServer(tmp, db, key string) func(string) (*exec.Cmd, error) {
	return func(port string) (*exec.Cmd, error) {
		stub, err := filepath.Abs("tests/parity/stub.js")
		if err != nil {
			return nil, err
		}
		envFile := filepath.Join(tmp, db+"-"+port+".env")
		env := []string{
			"HOST=127.0.0.1", "PORT=" + port, "NODE_ENV=production", "APP_KEY=" + key, "HASH_DRIVER=bcrypt",
			"DB_CONNECTION=mysql", "DB_HOST=" + dbHost, "DB_PORT=" + dbPort, "DB_USER=" + userFor(db), "DB_PASSWORD=" + dbPass, "DB_DATABASE=" + db,
		}
		if err := os.WriteFile(envFile, []byte(strings.Join(env, "\n")+"\n"), 0o600); err != nil {
			return nil, err
		}
		cmd := exec.Command("node", "server.js")
		cmd.Dir = oldRoot
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "TZ=Asia/Jakarta", "TMPDIR=" + tmp,
			"ENV_PATH=" + envFile, "NODE_OPTIONS=--require=" + stub, "PARITY_DB_PORT=" + dbPort,
		}
		return cmd, nil
	}
}

// goServer menjalankan API Go dari folder sementara, supaya .env di folder proyek tidak terbaca.
func goServer(tmp, db, key string, mail *mailbox) func(string) (*exec.Cmd, error) {
	return func(port string) (*exec.Cmd, error) {
		cmd := exec.Command(filepath.Join(tmp, "api"))
		cmd.Dir = tmp
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "TZ=Asia/Jakarta", "TMPDIR=" + tmp,
			"HOST=127.0.0.1", "PORT=" + port, "APP_KEY=" + key, "MAIL_HOST=127.0.0.1", "MAIL_PORT=" + mail.port, "MAIL_USER=", "SSL_CERT_FILE=" + mail.certFile,
			"DB_HOST=" + dbHost, "DB_PORT=" + dbPort, "DB_USER=" + userFor(db), "DB_PASSWORD=" + dbPass, "DB_DATABASE=" + db,
		}
		return cmd, nil
	}
}

// userFor memilih user yang hanya bisa membaca untuk database ref.
func userFor(db string) string {
	if db == "ref" {
		return "investa_ro"
	}
	return dbUser
}

func buildGo(ctx context.Context, tmp string) error {
	out, err := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(tmp, "api"), "./cmd/api").CombinedOutput()
	if err != nil {
		return fmt.Errorf("API Go tidak bisa di-build:\n%s", out)
	}
	return nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func freePort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	return port, err
}

func (a *api) start(ctx context.Context) error {
	port, err := freePort()
	if err != nil {
		return err
	}
	cmd, err := a.launch(port)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("", "parity-*.log")
	if err != nil {
		return err
	}
	if a.log != "" {
		os.Remove(a.log)
	}
	a.log, a.url, a.cmd, a.done = f.Name(), "http://127.0.0.1:"+port, cmd, make(chan struct{})
	cmd.Stdout, cmd.Stderr = f, f
	// Grup proses sendiri supaya Ctrl-C ditangani runner; Pdeathsig jika runner mati paksa.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	if err := cmd.Start(); err != nil {
		f.Close()
		return err
	}
	go func() {
		cmd.Wait()
		f.Close()
		close(a.done)
	}()

	for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); {
		select {
		case <-ctx.Done():
			a.stop()
			return ctx.Err()
		case <-a.done:
			return fmt.Errorf("API %s mati saat mulai:\n%s", a.label, a.readLog(0))
		case <-time.After(50 * time.Millisecond):
		}
		if !strings.Contains(a.readLog(0), a.proof) {
			continue
		}
		if conn, err := net.Dial("tcp", "127.0.0.1:"+port); err == nil {
			conn.Close()
			// Pemanasan, supaya kasus pertama tidak menanggung waktu membuka koneksi database.
			a.send(ctx, testCase{Path: "/api/migrasi/login/get_paket"})
			return nil
		}
	}
	log := a.readLog(0)
	a.stop()
	return fmt.Errorf("API %s tidak siap dalam 60 detik (menunggu %q di log):\n%s", a.label, a.proof, log)
}

func (a *api) dead() bool {
	select {
	case <-a.done:
		return true
	case <-time.After(5 * time.Millisecond):
		return false
	}
}

func (a *api) stop() {
	defer os.Remove(a.log)
	if a.dead() {
		return
	}
	syscall.Kill(-a.cmd.Process.Pid, syscall.SIGTERM)
	select {
	case <-a.done:
	case <-time.After(3 * time.Second):
		syscall.Kill(-a.cmd.Process.Pid, syscall.SIGKILL)
		<-a.done
	}
}

func (a *api) readLog(offset int64) string {
	data, _ := os.ReadFile(a.log)
	return string(data[min(offset, int64(len(data))):])
}

func (a *api) logSize() int64 {
	info, err := os.Stat(a.log)
	if err != nil {
		return 0
	}
	return info.Size()
}

// logSince mengambil baris log yang berguna: catatan stub.js, dan log API Go jika ia menjawab 5xx.
func (a *api) logSince(r response) (out []string) {
	for _, line := range strings.Split(a.readLog(r.logOffset), "\n") {
		if strings.HasPrefix(line, "[parity]") || (a.label == "baru" && r.status >= 500 && line != "") {
			out = append(out, line)
		}
	}
	if a.mail != nil {
		for _, subject := range a.mail.take() {
			out = append(out, "[parity] email ditahan: "+subject)
		}
	}
	return out[:min(len(out), 10)]
}

// settle menunggu sampai tidak ada penulisan lagi, karena sebagian controller lama menjawab
// sebelum semua query-nya selesai. Hasilnya tabel yang ditulis oleh kasus ini.
func (a *api) settle(ctx context.Context) ([]string, error) {
	prev, err := a.counts(ctx)
	for err == nil {
		time.Sleep(25 * time.Millisecond)
		var now map[string]int64
		if now, err = a.counts(ctx); err == nil && maps.Equal(prev, now) {
			break
		}
		prev = now
	}
	if err != nil {
		return nil, err
	}
	tables, err := a.written(ctx, a.last)
	a.last = prev
	return tables, err
}

var placeholder = regexp.MustCompile(`\$\{(\w+)\}`)

func (a *api) expand(text string) string {
	return a.expandWith(text, func(s string) string { return s })
}

// expandWith mengganti ${nama} dengan nilainya. Nama yang tidak dikenal dibiarkan dan ditolak oleh request.
func (a *api) expandWith(text string, escape func(string) string) string {
	return placeholder.ReplaceAllStringFunc(text, func(m string) string {
		if v, ok := a.vars[m[2:len(m)-1]]; ok {
			return escape(v)
		}
		return m
	})
}

func (a *api) expandAny(v any) any {
	switch x := v.(type) {
	case string:
		return a.expand(x)
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			out[k] = a.expandAny(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = a.expandAny(e)
		}
		return out
	}
	return v
}

func (a *api) values(m map[string]any) url.Values {
	out := url.Values{}
	for k, v := range m {
		list, ok := v.([]any)
		if !ok {
			list = []any{v}
		}
		for _, e := range list {
			if e == nil {
				e = ""
			}
			out.Add(k, a.expand(fmt.Sprint(e)))
		}
	}
	return out
}

func (a *api) request(ctx context.Context, c testCase) (*http.Request, error) {
	target := a.url + a.expandWith(c.Path, url.PathEscape)
	if len(c.Query) > 0 {
		target += "?" + a.values(c.Query).Encode()
	}
	body, contentType := "", ""
	switch {
	case c.JSON != nil:
		data, err := json.Marshal(a.expandAny(c.JSON))
		if err != nil {
			return nil, err
		}
		body, contentType = string(data), "application/json"
	case c.Form != nil:
		body, contentType = a.values(c.Form).Encode(), "application/x-www-form-urlencoded"
	case c.Raw != "":
		body = a.expand(c.Raw)
	}
	method := c.Method
	if method == "" {
		method = "GET"
	}
	if m := placeholder.FindString(target + body); m != "" {
		return nil, fmt.Errorf("variabel %s belum ada: isi lewat vars, atau jalankan juga kasus yang menyimpannya", m)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json, text/plain, */*") // seperti axios
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range c.Headers {
		req.Header.Set(k, a.expand(v))
	}
	return req, nil
}

var client = &http.Client{
	Timeout:       2 * time.Minute,
	Transport:     &http.Transport{DisableCompression: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type response struct {
	status      int
	contentType string
	header      http.Header
	body        any // nil jika kosong, string jika bukan JSON
	took        time.Duration
	logOffset   int64
	err         error
}

func (a *api) send(ctx context.Context, c testCase) response {
	r := response{logOffset: a.logSize()}
	req, err := a.request(ctx, c)
	if err != nil {
		r.err = err
		return r
	}
	begin := time.Now()
	res, err := client.Do(req)
	var raw []byte
	if err == nil {
		raw, err = io.ReadAll(res.Body)
		res.Body.Close()
	}
	r.took = time.Since(begin)
	if err != nil {
		r.err = errors.New("tidak ada respons: " + errors.Unwrap(err).Error())
		return r
	}
	r.status, r.header = res.StatusCode, res.Header
	r.contentType, _, _ = mime.ParseMediaType(res.Header.Get("Content-Type"))
	if len(raw) > 0 {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if !json.Valid(raw) || dec.Decode(&r.body) != nil {
			r.body = string(raw)
		}
	}
	return r
}

// text mengambil satu nilai dari body, untuk save.
func (r response) text(path string) string {
	v := r.body
	for _, k := range strings.Split(path, ".") {
		switch x := v.(type) {
		case map[string]any:
			v = x[k]
		case []any:
			i, err := strconv.Atoi(k)
			if err != nil || i >= len(x) {
				return ""
			}
			v = x[i]
		default:
			return ""
		}
	}
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// isAdonisError mengenali respons galat bawaan framework lama, yang isinya bukan bagian dari kontrak API.
func (r response) isAdonisError() bool {
	m, ok := r.body.(map[string]any)
	if !ok {
		return false
	}
	for k := range m {
		if k != "name" && k != "message" && k != "code" && k != "status" {
			return false
		}
	}
	return r.status >= 400 && m["name"] != nil && m["message"] != nil
}

func (r response) message() any {
	return r.body.(map[string]any)["message"]
}
