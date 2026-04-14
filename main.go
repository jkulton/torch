package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

//go:embed templates static
var embedded embed.FS

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	port := flag.String("port", "5005", "server port")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	staticFS, err := fs.Sub(embedded, "static")
	if err != nil {
		log.Fatalf("Failed to create static sub-filesystem: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/", newHandler(cfg, embedded))

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("Torch listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
