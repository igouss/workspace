package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"workspace-manager/internal/auth"
	"workspace-manager/internal/db"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/server"
	"workspace-manager/internal/sse"
)

//go:embed web/dist
var webDist embed.FS

func main() {
	port := flag.String("port", "7690", "listen port")
	dataDir := flag.String("data-dir", "", "data directory (default: ~/.local/share/workspace-manager/)")
	flag.Parse()

	if *dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("cannot determine home dir:", err)
		}
		*dataDir = filepath.Join(home, ".local", "share", "workspace-manager")
	}

	database, err := db.Open(filepath.Join(*dataDir, "data.db"))
	if err != nil {
		log.Fatalf("db.Open: %v", err)
	}

	if err := db.MigrateFromJSON(database, filepath.Join(*dataDir, "tasks.json")); err != nil {
		log.Printf("db: MigrateFromJSON: %v", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("cannot determine home dir:", err)
	}
	projectsRoot := filepath.Join(home, "IdeaProjects")

	// Serve the pre-built SPA from the embedded web/dist directory.
	// Sub-FS strips the "web/dist" prefix so the file server root is the dist dir.
	distFS, err := fs.Sub(webDist, "web/dist")
	if err != nil {
		log.Fatalf("fs.Sub web/dist: %v", err)
	}

	mgr := manager.New()
	broker := sse.NewBroker()
	srv := server.New(mgr, database, projectsRoot, broker, distFS)
	handler := auth.Middleware(database)(srv)

	log.Printf("Listening on :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, handler))
}
