// Universal Dumper backend: static analysis service for ELF/PE/DEX/APK
// and Unity IL2CPP/Mono payloads. Standard library only.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"universal-dumper/internal/api/handlers"
	"universal-dumper/internal/api/middleware"
	"universal-dumper/internal/storage"
)

func envInt(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
		log.Printf("env %s tidak valid (%q), memakai default %d", key, v, def)
	}
	return def
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := envStr("PORT", "8080")
	uploadDir := envStr("UPLOAD_DIR", "uploads")
	resultDir := envStr("RESULT_DIR", "results")
	maxUploadMB := envInt("MAX_UPLOAD_MB", 200)
	workers := int(envInt("WORKERS", 4))
	timeout := time.Duration(envInt("JOB_TIMEOUT_SEC", 300)) * time.Second

	store, err := storage.New(uploadDir, resultDir)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	manager, err := handlers.NewManager(store, workers, timeout)
	if err != nil {
		log.Fatalf("manager: %v", err)
	}
	srv := &handlers.Server{Manager: manager, Store: store, MaxUploadMB: maxUploadMB}
	handler := middleware.Recover(middleware.Logger(middleware.CORS(srv.Routes())))

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("universal-dumper backend listening on :%s (workers=%d, maxUpload=%dMB, timeout=%s)",
			port, workers, maxUploadMB, timeout)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
