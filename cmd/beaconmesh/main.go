package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-124/internal/api"
)

func main() {
	address := envOrDefault("BEACONMESH_ADDR", "127.0.0.1:21224")
	dataDir := envOrDefault("BEACONMESH_DATA", filepath.Join(os.TempDir(), "beaconmesh-data"))
	system, err := api.NewSystem(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer system.Close()
	server := &http.Server{
		Addr: address, Handler: api.NewRouter(system), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-done
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	log.Printf("beaconmesh listening on %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
