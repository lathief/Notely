package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	httpDelivery "notely/internal/delivery/http"
	"notely/internal/delivery/ws"
	"notely/internal/repository/mysql"
	"notely/internal/usecase"
	"notely/internal/worker"
	"notely/pkg/wstoken"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"golang.org/x/sync/errgroup"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(runHealthcheck(os.Getenv("PORT")))
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	wsSigner, err := wstoken.NewSignerFromEnv(10 * time.Minute)
	if err != nil {
		fatal("konfigurasi WS_TOKEN_SECRET tidak valid", err)
	}

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true"
	}

	var db *sqlx.DB
	// Hanya koneksi yang diulang. Kegagalan migrasi bukan masalah sementara, jadi tidak diulang.
	if err := retry(30, 2*time.Second, time.Sleep, func() (err error) {
		db, err = sqlx.Connect("mysql", dsn)
		return err
	}); err != nil {
		fatal("gagal koneksi ke MySQL", err)
	}
	if err := mysql.Migrate(db.DB); err != nil {
		fatal("gagal menjalankan migrasi", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	noteRepo := mysql.NewNoteMySQLRepository(db)
	noteUC := usecase.NewNoteUsecase(noteRepo)
	deviceUC := usecase.NewDeviceUsecase(mysql.NewDeviceNoteMySQLRepository(db))
	wsHub := ws.NewHub(noteUC)

	rootCtx, stopSignal := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignal()

	app := httpDelivery.NewApp(noteUC, deviceUC, wsHub, httpDelivery.Options{
		AllowedOrigins: splitList(os.Getenv("ALLOWED_ORIGINS")),
		ProxyHeader:    os.Getenv("PROXY_HEADER"),
		TrustedProxies: splitList(os.Getenv("TRUSTED_PROXIES")),

		CreateLimitPerMinute:   envInt("CREATE_RATE_LIMIT"),
		APILimitPerMinute:      envInt("API_RATE_LIMIT"),
		APIReadLimitPerMinute:  envInt("API_READ_RATE_LIMIT"),
		APIWriteLimitPerMinute: envInt("API_WRITE_RATE_LIMIT"),
		WSSigner:               wsSigner,
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	g, gCtx := errgroup.WithContext(rootCtx)

	g.Go(func() error {
		worker.StartCleanupWorker(gCtx, noteRepo, 15*time.Minute)
		return nil
	})

	g.Go(func() error {
		slog.Info("server berjalan", "port", port)
		if err := app.Listen(":" + port); err != nil && gCtx.Err() == nil {
			return err
		}
		return nil
	})

	g.Go(func() error {
		<-gCtx.Done()
		slog.Info("menutup server secara graceful")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := wsHub.Shutdown(shutdownCtx); err != nil {
			slog.Error("gagal flush sebagian room saat shutdown", "err", err)
		}
		if err := app.ShutdownWithTimeout(15 * time.Second); err != nil {
			slog.Error("gagal menutup HTTP server secara graceful", "err", err)
		}
		if err := db.Close(); err != nil {
			slog.Error("gagal menutup koneksi pool MySQL", "err", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		fatal("server berhenti karena error", err)
	}
}

func fatal(msg string, err error) {
	slog.Error(msg, "err", err)
	os.Exit(1)
}

func runHealthcheck(port string) int {
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// envInt membaca bilangan bulat dari env. Kosong atau tidak valid mengembalikan 0 (artinya: pakai default).
func envInt(key string) int {
	v := os.Getenv(key)
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		slog.Warn("nilai env tidak valid, memakai default", "key", key, "value", v)
		return 0
	}
	return n
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
