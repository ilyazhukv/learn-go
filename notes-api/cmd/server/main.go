package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/ilyazhukv/learn-go/notes-api/internal/server"
	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

func main() {
	store := storage.New()
	srv := server.New(store)

	fmt.Println("Server running on http://127.0.0.1:8080")
	if err := http.ListenAndServe("127.0.0.1:8080", srv.Mux()); err != nil {
		fmt.Fprintf(os.Stderr, "Err: %v\n", err)
		os.Exit(1)
	}
}
