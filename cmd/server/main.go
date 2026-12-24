package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"justlearn/internal/server"
	"justlearn/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dataDir := flag.String("data", "data", "Path to notes data directory")
	webDist := flag.String("web", "web/dist", "Path to built Vue 3 static dist directory")
	validateOnly := flag.Bool("validate", false, "Validate all notes against schema and exit")
	rebuildIdx := flag.Bool("rebuild-index", false, "Rebuild data/index.json from data/notes/* and exit")
	flag.Parse()

	st := store.NewFileStore(*dataDir)
	ctx := context.Background()

	if *rebuildIdx {
		if err := st.RebuildIndex(ctx); err != nil {
			log.Fatalf("rebuild index failed: %v", err)
		}
		fmt.Println("Successfully rebuilt data/index.json")
		return
	}

	if *validateOnly {
		if err := st.ValidateAll(ctx); err != nil {
			log.Fatalf("validation failed: %v", err)
		}
		fmt.Println("All notes and index.json are valid!")
		return
	}

	r := server.NewRouter(server.Config{
		WebDistDir: *webDist,
		DataDir:    *dataDir,
		Store:      st,
	})

	log.Printf("JustLearn server listening on http://localhost%s", *addr)
	if err := r.Run(*addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
