// Package mail mengirim email dari template HTML lewat SMTP.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	netmail "net/mail"
	"net/smtp"
	"time"

	"api-investalearning-go/internal/config"
)

const timeout = 15 * time.Second

//go:embed templates/*.html
var files embed.FS

var templates = template.Must(template.New("").Option("missingkey=error").ParseFS(files, "templates/*.html"))

type Mailer struct {
	cfg config.Mail
	tls *tls.Config
}

func New(cfg config.Mail) *Mailer {
	return &Mailer{cfg: cfg, tls: &tls.Config{ServerName: cfg.Host}}
}

// Send mengirim template name ke satu alamat. MAIL_HOST kosong berarti email dilewati.
func (m *Mailer) Send(ctx context.Context, to, subject, name string, data map[string]any) error {
	msg, rcpt, err := m.message(to, subject, name, data)
	if err != nil {
		return err
	}
	if m.cfg.Host == "" {
		slog.Warn("email dilewati karena MAIL_HOST kosong", "template", name)
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(m.cfg.Host, m.cfg.Port))
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	if m.cfg.Port == "465" {
		conn = tls.Client(conn, m.tls)
	}
	return m.deliver(conn, rcpt, msg)
}

func (m *Mailer) deliver(conn net.Conn, rcpt string, msg []byte) error {
	c, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return err
	}
	if _, encrypted := conn.(*tls.Conn); !encrypted {
		if err := c.StartTLS(m.tls); err != nil {
			return err
		}
	}
	if m.cfg.User != "" {
		if err := c.Auth(smtp.PlainAuth("", m.cfg.User, m.cfg.Password, m.cfg.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(m.cfg.From); err != nil {
		return err
	}
	if err := c.Rcpt(rcpt); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	c.Quit() // pesan sudah diterima server
	return nil
}

func (m *Mailer) message(to, subject, name string, data map[string]any) ([]byte, string, error) {
	addr, err := netmail.ParseAddress(to)
	if err != nil {
		return nil, "", errors.New("alamat email tujuan tidak valid") // tanpa alamatnya, karena masuk log
	}
	var body bytes.Buffer
	if err := templates.ExecuteTemplate(&body, name+".html", data); err != nil {
		return nil, "", err
	}
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\n", m.cfg.From, addr.Address, subject, time.Now().Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b64 := base64.StdEncoding.EncodeToString(body.Bytes())
	for len(b64) > 76 {
		msg.WriteString(b64[:76] + "\r\n")
		b64 = b64[76:]
	}
	msg.WriteString(b64 + "\r\n")
	return msg.Bytes(), addr.Address, nil
}
