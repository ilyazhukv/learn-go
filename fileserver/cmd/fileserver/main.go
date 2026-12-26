// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	fAddr := flag.String("addr", "127.0.0.1:2026", "server address")
	fDir := flag.String("dir", ".", "directory for sharing")
	flag.Parse()

	abs, err := filepath.Abs(*fDir)
	if err != nil {
		log.Fatalln("filepath.Abs error:", err)
	}

	ln, err := net.Listen("tcp", *fAddr)
	if err != nil {
		log.Fatalln("Server listen error:", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { handle(w, r, abs) })

	fmt.Println("Server listen:", ln.Addr().String())
	if err := http.Serve(ln, mux); err != nil {
		log.Fatalln("Server serve error:", err)
	}
}

func handle(w http.ResponseWriter, r *http.Request, dir string) {
	path := r.URL.Path
	log.Println("path:", path)

	joined := filepath.Join(dir, path)
	log.Println("joined:", joined)

	rel, err := filepath.Rel(dir, joined)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	log.Println("rel:", rel)

	fi, err := os.Stat(joined)
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if fi.IsDir() {
		if !strings.HasSuffix(path, "/") {
			http.Redirect(w, r, path+"/", http.StatusPermanentRedirect)
			return
		}

		de, err := os.ReadDir(joined)
		if errors.Is(err, os.ErrPermission) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		} else if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		var b strings.Builder
		b.WriteString("<html><body>")
		if path != "/" {
			b.WriteString("<a href=\"../\">../</a><br>\n")
		}
		for _, e := range de {
			name := html.EscapeString(e.Name())
			href := url.PathEscape(name)
			if e.IsDir() {
				name += "/"
				href += "/"
			}
			fmt.Fprintf(&b, "<a href=%q>%s</a><br>\n", href, name)
		}
		b.WriteString("</body></html>")

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(b.String()))
	} else {
		f, err := os.Open(joined)
		if errors.Is(err, os.ErrPermission) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		} else if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(joined)))
		w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
		io.Copy(w, f)
	}
}
