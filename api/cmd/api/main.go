package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // data zona waktu ikut di binary, tidak bergantung pada server

	"gorm.io/gorm"

	"api-investalearning-go/internal/admin"
	"api-investalearning-go/internal/auth"
	"api-investalearning-go/internal/banksoal"
	"api-investalearning-go/internal/berita"
	"api-investalearning-go/internal/config"
	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/konten"
	"api-investalearning-go/internal/langganan"
	"api-investalearning-go/internal/laporan"
	"api-investalearning-go/internal/mail"
	"api-investalearning-go/internal/middleware"
	"api-investalearning-go/internal/peserta"
	"api-investalearning-go/internal/sertifikat"
	"api-investalearning-go/internal/ujian"
	"api-investalearning-go/internal/vidcon"
)

// Jam di database adalah WIB tanpa keterangan zona. Zonanya ditetapkan di sini supaya setelan TZ
// server (sering UTC) tidak menggeser jam yang dibaca, ditulis, dan ditampilkan.
func init() {
	wib, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatalf("zona waktu: %v", err)
	}
	time.Local = wib
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}
	db, err := database.Open(cfg.DB)
	if err != nil {
		log.Fatalf("koneksi database: %v", err)
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           middleware.Wrap(routes(cfg, db), cfg.APIKey),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		log.Print("berhenti, menunggu request yang sedang berjalan")
		wait, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		srv.Shutdown(wait)
	}()

	log.Printf("API jalan di http://%s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// routes merakit setiap modul: repository, lalu service, lalu handler.
func routes(cfg config.Config, db *gorm.DB) *httpx.Router {
	r := httpx.NewRouter()
	r.Handle("GET /health", func(w http.ResponseWriter, req *http.Request) error {
		if err := db.WithContext(req.Context()).Exec("SELECT 1").Error; err != nil {
			return httpx.Fail(http.StatusServiceUnavailable, "database tidak tersambung")
		}
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200})
	})

	auth.NewHandler(auth.NewService(auth.NewMySQLRepository(db), mail.New(cfg.Mail), cfg.AppKey, cfg.SiteURL)).Register(r)
	admin.NewHandler(admin.NewService(admin.NewMySQLRepository(db))).Register(r)
	peserta.NewHandler(peserta.NewService(peserta.NewMySQLRepository(db))).Register(r)
	banksoal.NewHandler(banksoal.NewService(banksoal.NewMySQLRepository(db))).Register(r)
	ujian.NewHandler(ujian.NewService(ujian.NewMySQLRepository(db))).Register(r)
	laporan.NewHandler(laporan.NewService(laporan.NewMySQLRepository(db))).Register(r)
	sertifikat.NewHandler(sertifikat.NewService(sertifikat.NewMySQLRepository(db))).Register(r)
	vidcon.NewHandler(vidcon.NewService(vidcon.NewMySQLRepository(db))).Register(r)
	konten.NewHandler(konten.NewService(konten.NewMySQLRepository(db))).Register(r)
	berita.NewHandler(berita.NewService(berita.NewMySQLRepository(db))).Register(r)
	langganan.NewHandler(langganan.NewService(langganan.NewMySQLRepository(db))).Register(r)
	return r
}
