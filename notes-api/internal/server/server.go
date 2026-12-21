package server

import (
	"net/http"

	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

type Server struct {
	store *storage.Storage
}

func New(store *storage.Storage) *Server {
	return &Server{store: store}
}

func (srv *Server) Mux() *http.ServeMux {
	mux := http.NewServeMux()

	return mux
}
