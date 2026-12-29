package mail

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"api-investalearning-go/internal/config"
)

// smtpPalsu melayani satu sesi SMTP dan mengembalikan isi DATA lewat channel.
func smtpPalsu(t *testing.T) (*Mailer, <-chan string) {
	t.Helper()
	web := httptest.NewTLSServer(nil) // hanya diambil sertifikatnya
	t.Cleanup(web.Close)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { conn.Close() }()
		rd := bufio.NewReader(conn)
		say := func(s string) { conn.Write([]byte(s + "\r\n")) }
		say("220 siap")
		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			switch strings.ToUpper(line[:4]) {
			case "EHLO":
				say("250-uji\r\n250-STARTTLS\r\n250 AUTH PLAIN")
			case "STAR":
				say("220 mulai")
				conn = tls.Server(conn, web.TLS)
				rd = bufio.NewReader(conn)
			case "DATA":
				say("354 kirim")
				var b strings.Builder
				for {
					l, err := rd.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				got <- b.String()
				say("250 ok")
			case "AUTH":
				if _, ok := conn.(*tls.Conn); !ok {
					say("530 wajib TLS")
					continue
				}
				say("235 ok")
			default:
				say("250 ok")
			}
		}
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	m := New(config.Mail{Host: host, Port: port, User: "u", Password: "p", From: "admin@example.com"})
	pool := x509.NewCertPool()
	pool.AddCert(web.Certificate())
	m.tls.RootCAs = pool
	return m, got
}

func TestSendSTARTTLS(t *testing.T) {
	m, got := smtpPalsu(t)
	link := "https://example.com/login/change-password?verification=p.1.x&key=UID1"
	err := m.Send(context.Background(), "uji@example.com", "Reset", "reset", map[string]any{"username": "<b>uji</b>", "link": link})
	if err != nil {
		t.Fatal(err)
	}
	head, b64, _ := strings.Cut(<-got, "\r\n\r\n")
	if !strings.Contains(head, "To: <uji@example.com>") {
		t.Errorf("header salah: %s", head)
	}
	body, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(b64, "\r\n", ""))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "&lt;b&gt;uji") || !strings.Contains(string(body), strings.ReplaceAll(link, "&", "&amp;")) {
		t.Error("isi email tidak di-escape atau tautannya berubah")
	}
}

func TestAlamatTidakBisaMenyisipkanHeader(t *testing.T) {
	m := New(config.Mail{})
	if err := m.Send(context.Background(), "a@example.com\r\nBcc: b@example.com", "x", "reset", nil); err == nil {
		t.Error("alamat dengan baris baru harus ditolak")
	}
}
