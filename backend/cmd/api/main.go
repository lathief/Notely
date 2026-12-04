package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpDelivery "notely/internal/delivery/http"
	"notely/internal/delivery/ws"
	"notely/internal/repository/mysql"
	"notely/internal/usecase"
	"notely/internal/worker"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jmoiron/sqlx"
)

func main() {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true"
	}

	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatalf("gagal koneksi ke MySQL: %v", err)
	}
	if err := mysql.Migrate(db.DB); err != nil {
		log.Fatalf("gagal menjalankan migrasi: %v", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	noteRepo := mysql.NewNoteMySQLRepository(db)
	noteUC := usecase.NewNoteUsecase(noteRepo)
	wsHub := ws.NewHub(noteUC)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	go worker.StartCleanupWorker(workerCtx, noteRepo, 15*time.Minute)

	app := fiber.New(fiber.Config{
		AppName: "Notely API v1",
	})
	app.Use(logger.New())
	app.Use(cors.New())
	app.Use("/api/v1/notes", limiter.New(limiter.Config{
		Max:        60,
		Expiration: 1 * time.Minute,
	}))

	httpDelivery.RegisterRoutes(app, noteUC, wsHub)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Printf("server berhenti: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Menutup server secara graceful...")
	stopWorker()
	_ = app.Shutdown()
}
