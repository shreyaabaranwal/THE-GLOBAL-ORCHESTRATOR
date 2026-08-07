package main

import (
	"log"

	"github.com/shreyaabaranwal/gpo/internal/api"
	"github.com/shreyaabaranwal/gpo/internal/config"
)

func main() {
	cfg := config.Load()
	server := api.NewServer(cfg.APIAddr)
	log.Fatal(server.Start())
}