package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"library/internal/config"
	"library/internal/infrastructure/security"
	"library/internal/infrastructure/sqlite"
	"library/internal/infrastructure/system"
	"library/internal/seed"
	"library/internal/service"
	httpapi "library/internal/transport/http"
	"library/web"
)

func main() {
	cfg := config.Load()

	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	users := sqlite.NewUserRepo(db)
	books := sqlite.NewBookRepo(db)
	loans := sqlite.NewLoanRepo(db)
	uow := sqlite.NewUnitOfWork(db)
	hasher := security.NewBcryptHasher()
	tokens := security.NewHMACTokenIssuer(cfg.AppSecret)
	clock := system.NewClock()

	authSvc := service.NewAuthService(users, hasher, tokens)
	bookSvc := service.NewBookService(books)
	loanSvc := service.NewLoanService(uow, loans, clock)

	if cfg.Seed {
		if err := seed.Run(context.Background(), users, authSvc, bookSvc, loanSvc); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	dist, err := fs.Sub(web.FS, "dist")
	if err != nil {
		log.Fatalf("embed dist: %v", err)
	}

	srvAPI := httpapi.NewServer(authSvc, bookSvc, loanSvc)
	handler := httpapi.NewRouter(srvAPI, tokens, dist, cfg.DevCORS)

	addr := ":" + cfg.Port
	url := "http://localhost:" + cfg.Port
	httpSrv := &http.Server{Addr: addr, Handler: handler}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "پورت %s در حال استفاده است. برنامه دیگری را ببندید یا PORT دیگری تنظیم کنید.\n", cfg.Port)
		os.Exit(1)
	}

	printBanner(url)

	if !cfg.NoBrowser {
		_ = system.OpenBrowser(url)
	}

	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	fmt.Println("خاموش شد.")
}

func printBanner(url string) {
	fmt.Println("========================================")
	fmt.Println("  کتابخانه دانشگاه آماده است")
	fmt.Println("  آدرس: " + url)
	fmt.Println("  مدیر: admin / admin123")
	fmt.Println("  عضو:  ali / member123")
	fmt.Println("========================================")
}
