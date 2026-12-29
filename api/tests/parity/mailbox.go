package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"html"
	"math/big"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// mailbox adalah server SMTP di 127.0.0.1 yang menampung email API Go di memori dan tidak meneruskannya.
type mailbox struct {
	port, certFile string
	tls            *tls.Config
	mu             sync.Mutex
	subjects       []string
	link           url.Values // query tautan di email terakhir, sumber token reset untuk save
}

func newMailbox(certFile string) (*mailbox, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(24 * time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		return nil, err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	m := &mailbox{certFile: certFile, tls: &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}}
	_, m.port, _ = net.SplitHostPort(l.Addr().String())
	go func() { // berjalan sampai runner selesai
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go m.serve(conn)
		}
	}()
	return m, nil
}

func (m *mailbox) serve(conn net.Conn) {
	defer func() { conn.Close() }()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	r := bufio.NewReader(conn)
	fmt.Fprint(conn, "220 parity\r\n")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		switch verb := strings.ToUpper(strings.TrimSpace(line)); {
		case strings.HasPrefix(verb, "EHLO"):
			fmt.Fprint(conn, "250-parity\r\n250 STARTTLS\r\n")
		case verb == "STARTTLS":
			fmt.Fprint(conn, "220 siap\r\n")
			conn = tls.Server(conn, m.tls)
			r = bufio.NewReader(conn)
		case verb == "DATA":
			fmt.Fprint(conn, "354 kirim\r\n")
			var msg strings.Builder
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if line == ".\r\n" {
					break
				}
				msg.WriteString(line)
			}
			m.receive(msg.String())
			fmt.Fprint(conn, "250 ok\r\n")
		case verb == "QUIT":
			fmt.Fprint(conn, "221 selesai\r\n")
			return
		default:
			fmt.Fprint(conn, "250 ok\r\n")
		}
	}
}

var resetQuery = regexp.MustCompile(`change-password\?([^"]+)"`)

func (m *mailbox) receive(msg string) {
	head, body, _ := strings.Cut(msg, "\r\n\r\n")
	text, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(body, "\r\n", ""))
	_, subject, _ := strings.Cut(head, "\r\nSubject: ")
	subject, _, _ = strings.Cut(subject, "\r\n")
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subjects = append(m.subjects, subject)
	if q := resetQuery.FindStringSubmatch(string(text)); q != nil {
		m.link, _ = url.ParseQuery(html.UnescapeString(q[1]))
	}
}

// take mengembalikan judul email yang masuk sejak panggilan sebelumnya.
func (m *mailbox) take() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.subjects
	m.subjects = nil
	return out
}

// param mengambil satu nilai dari tautan di email terakhir.
func (m *mailbox) param(name string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.link.Get(name)
}
