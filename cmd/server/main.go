package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tejasrai/knowledge-mapper/internal/api"
	"github.com/tejasrai/knowledge-mapper/internal/graph"
)

func main() {
	ctx := context.Background()
	store, closeStore, err := graph.NewStore(ctx, graph.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}
	defer closeStore()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: api.NewHandler(store), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Printf("Knowledge Mapper listening on http://localhost:%s/graphql", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	<-signals
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
