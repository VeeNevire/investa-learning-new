// Package config membaca konfigurasi dari environment dan file .env.
package config

import (
	"errors"
	"net"
	"os"
	"strings"
)

type Config struct {
	Host    string
	Port    string
	APIKey  string // wajib jika Host bukan loopback
	AppKey  string // penanda tangan token reset password
	SiteURL string // alamat situs untuk tautan di email
	DB      DB
	Mail    Mail
}

type DB struct {
	Host, Port, User, Password, Name string
	Socket                           string // path unix socket; jika diisi, Host dan Port diabaikan
}

// Mail kosong (Host == "") berarti email tidak dikirim.
type Mail struct {
	Host, Port, User, Password, From string
}

// Load membaca .env di folder kerja. Environment proses menang atas isi file.
func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		Host:    env("HOST", "127.0.0.1"),
		Port:    env("PORT", "3334"),
		APIKey:  os.Getenv("API_KEY"),
		AppKey:  os.Getenv("APP_KEY"),
		SiteURL: env("SITE_URL", "https://investalearning.com/"),
		DB: DB{
			Host:     env("DB_HOST", "127.0.0.1"),
			Port:     env("DB_PORT", "3306"),
			Socket:   os.Getenv("DB_SOCKET"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     env("DB_DATABASE", "investalearning"),
		},
		Mail: Mail{
			Host:     os.Getenv("MAIL_HOST"),
			Port:     env("MAIL_PORT", "465"),
			User:     os.Getenv("MAIL_USER"),
			Password: os.Getenv("MAIL_PASSWORD"),
			From:     env("MAIL_FROM", "admin@investalearning.com"),
		},
	}
	if len(c.AppKey) < 32 {
		return c, errors.New("APP_KEY wajib diisi, minimal 32 karakter")
	}
	if c.APIKey == "" && !isLoopback(c.Host) {
		return c, errors.New("API_KEY wajib diisi jika HOST bukan 127.0.0.1, karena API ini tidak punya login lain")
	}
	return c, nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(key, "#") {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
			value = value[1 : n-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
