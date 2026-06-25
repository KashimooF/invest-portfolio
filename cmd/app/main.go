package main

import (
	"context"
	"invest-search/internal/handler"
	"invest-search/internal/pricefetcher"
	"invest-search/internal/repository"
	"invest-search/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {

	ctx := context.Background()

	if err := godotenv.Load(); err != nil {

		log.Println("Предупржедение: .env файл не найден,используются системные пременные ")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL не установлена")
	}

	db, err := pgxpool.New(ctx, dbUrl)

	if err != nil {
		log.Fatal("Ошибка открытия БД")
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("База данных не отвечает", err)
	}

	log.Println("База данных успешно подключена")

	realFetcher := pricefetcher.NewRealPriceFetcher()
	repo := repository.NewPosgresRepo(db)
	svc := service.NewPurchaseService(repo, realFetcher)
	h := handler.NewPurchaseHandler(svc)

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	updater := service.NewPriceUpdater(repo, realFetcher, 5*time.Minute)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/purchases", h.CreatePurchase)
	r.Get("/purchases", h.GetPurchases)
	r.Get("/purchases/{id}/profit", h.GetProfit)
	r.Get("/purchases/{id}/profit/cached", h.GetCachedProfit)

	r.Get("/serach", h.Search)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`"status":"ok"`))
	})

	fileSever := http.FileServer(http.Dir("./web"))
	r.Handle("/", fileSever)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Printf("Сервер запущен на порту %s", port)

	go updater.Start(ctx)

	srv := &http.Server{Addr: ":" + port, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Wrong server")
		}
	}()

	<-sigChan

	log.Println("Get signal completion ,off...")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {

		log.Fatalf("Wrong when sopping server :%v", err)
	}
	log.Println("Сервер остановлен")
}
