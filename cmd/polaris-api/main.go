package main

import (
	"flag"
	"log"
	"os"

	"polarisdata/internal/app"
)

func main() {
	dbPath := flag.String("db", "polarisdata.db", "database file path")
	port := flag.Int("port", 8080, "HTTP server port")
	namespace := flag.String("namespace", "polarisdata", "Kubernetes namespace")
	version := flag.String("version", "latest", "component version")
	devFrontend := flag.Bool("dev-frontend", false, "proxy frontend to Vite dev server at localhost:5173")
	flag.Parse()

	cfg := app.Config{
		DBPath:      *dbPath,
		Port:        *port,
		Namespace:   *namespace,
		Version:     *version,
		DevFrontend: *devFrontend,
	}

	if err := app.RunWithSignal(cfg); err != nil {
		log.Fatalf("application error: %v", err)
		os.Exit(1)
	}
}