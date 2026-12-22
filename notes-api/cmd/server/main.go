package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/ilyazhukv/learn-go/notes-api/internal/server"
	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

func main() {
	store := storage.New()
	srv := server.New(store)

	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatalln("Server listen error:", err)
	}

	fmt.Println("Server running on", ln.Addr().String())
	if err := http.Serve(ln, srv.Mux()); err != nil {
		log.Fatalln("Server serve error:", err)
	}
}
