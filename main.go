package main

import (
	"embed"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"workspace-manager/internal/auth"
	"workspace-manager/internal/db"
	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/server"
	"workspace-manager/internal/sse"
)

//go:embed web/index.html
var content embed.FS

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

	indexHTML, err := content.ReadFile("web/index.html")
	if err != nil {
		log.Fatal("embedded index.html not found")
	}

	store, err := kanban.NewStore(*dataDir)
	if err != nil {
		log.Fatal("kanban store:", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("cannot determine home dir:", err)
	}
	projectsRoot := filepath.Join(home, "IdeaProjects")

	mgr := manager.New()
	broker := sse.NewBroker()
	srv := server.New(mgr, indexHTML, store, database, projectsRoot, broker)
	handler := auth.Middleware(database)(srv)

	log.Printf("Listening on :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, handler))
}
