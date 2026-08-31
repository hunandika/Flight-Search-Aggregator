package main

import (
	"log"
	"net/http"

	"bookcabin-flight-search/internal/config"
	"bookcabin-flight-search/internal/logger"
	"bookcabin-flight-search/internal/server"
	searchcfg "bookcabin-flight-search/module/search/config"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	zapLog, err := logger.New(cfg.LogLevel)
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer func() { _ = zapLog.Sync() }()

	searchMod := searchcfg.New(zapLog)
	router := server.New(server.Handlers{
		Search: searchMod.Handler,
	}, zapLog)

	zapLog.Info("listening", zap.String("addr", ":"+cfg.HTTPPort))
	log.Fatal(http.ListenAndServe(":"+cfg.HTTPPort, router))
}
