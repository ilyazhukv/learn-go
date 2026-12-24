// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/ilyazhukv/learn-go/notes-api/internal/server"
	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

var version = "dev"

func main() {
	fAddr := flag.String("addr", "127.0.0.1:8080", "")
	fVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *fVersion == true {
		fmt.Println("notes-api version:", version)
		os.Exit(0)
	}

	store := storage.New()
	srv := server.New(store)

	ln, err := net.Listen("tcp", *fAddr)
	if err != nil {
		log.Fatalln("Server listen error:", err)
	}

	fmt.Println("Server running on", ln.Addr().String())
	if err := http.Serve(ln, srv.Mux()); err != nil {
		log.Fatalln("Server serve error:", err)
	}
}
