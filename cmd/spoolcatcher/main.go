package main

import (
	"flag"
	"log"
	"os"

	"github.com/plexa/spoolcatcher/internal/config"
	"github.com/plexa/spoolcatcher/internal/listener"
	"github.com/plexa/spoolcatcher/internal/processor"
	"github.com/plexa/spoolcatcher/internal/storage"
	"github.com/plexa/spoolcatcher/internal/web"
)

func main() {
	log.Printf("SpoolCatcher starting up...")
	cfgPath := flag.String("config", "./config.yaml", "path to config file")
	flag.Parse()

	log.Printf("SpoolCatcher #1 %v", cfgPath)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	log.Printf("SpoolCatcher #2")

	//logger, lf, err := logging.New(cfg)

	if err != nil {
		log.Fatalf("log error: %v", err)
	}

	//defer lf.Close()

	log.Printf("SpoolCatcher #3")

	if err := os.MkdirAll(storage.DataDir(cfg, "raw"), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(storage.DataDir(cfg, "txt"), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(storage.DataDir(cfg, "json"), 0755); err != nil {
		log.Fatal(err)
	}

	log.Printf("SpoolCatcher #4")

	writer := storage.NewWriter(cfg, nil)
	conv := processor.NewConverter(cfg, nil)
	norm := processor.NewNormalizer()
	pipe := processor.NewPipeline(cfg, nil, conv, norm, writer)

	go web.Serve(cfg, nil, writer)

	log.Printf("SpoolCatcher listening on %s (RAW/9100) — UI %s", cfg.Server.ListenAddr, cfg.Server.UIAddr)
	//logger.Infof("SpoolCatcher listening on %s (RAW/9100) — UI %s", cfg.Server.ListenAddr, cfg.Server.UIAddr)

	if err := listener.ListenAndServe(cfg, nil, pipe); err != nil {
		//logger.Errorf("listener error: %v", err)
		log.Fatalf("listener error: %v", err)
	} else {
		log.Printf("listener exited normally")
	}
}
