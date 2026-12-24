// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

type httpStatus struct {
	Status string `json:"status"`
}

type httpErr struct {
	Error string `json:"error"`
}

type Server struct {
	store *storage.Storage
}

func New(store *storage.Storage) *Server {
	return &Server{store: store}
}

func (srv *Server) Mux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", srv.handleHealth)

	mux.HandleFunc("POST /notes", srv.handleCreate)
	mux.HandleFunc("GET /notes", srv.handleList)
	mux.HandleFunc("GET /notes/{id}", srv.handleGet)
	mux.HandleFunc("PUT /notes/{id}", srv.handleUpdate)
	mux.HandleFunc("DELETE /notes/{id}", srv.handleDelete)

	return mux
}

func (srv *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode((httpStatus{Status: "OK"}))
}

func (srv *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var note, void storage.Note

	request := json.NewDecoder(r.Body)
	request.DisallowUnknownFields()
	err := request.Decode(&note)
	if err != nil {
		writeErr(w, "bad_request", http.StatusBadRequest, err)
		return
	}

	if err = request.Decode(&void); !errors.Is(err, io.EOF) {
		writeErr(w, "bad_request", http.StatusBadRequest, err)
		return
	}

	err = srv.store.Create(note.ID, note.Content)
	if errors.Is(err, storage.ErrInvalidID) {
		writeErr(w, "invalid_id", http.StatusBadRequest, err)
		return
	} else if errors.Is(err, storage.ErrAlreadyExists) {
		writeErr(w, "already_exists", http.StatusConflict, err)
		return
	} else if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (srv *Server) handleList(w http.ResponseWriter, r *http.Request) {
	notes := srv.store.List()
	reponse, err := json.Marshal(notes)
	if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(reponse)
}

func (srv *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	note, err := srv.store.Get(id)
	if errors.Is(err, storage.ErrInvalidID) {
		writeErr(w, "invalid_id", http.StatusBadRequest, err)
		return
	} else if errors.Is(err, storage.ErrNotFound) {
		writeErr(w, "not_found", http.StatusNotFound, err)
		return
	} else if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	response, err := json.Marshal(note)
	if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func (srv *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var note, void storage.Note

	request := json.NewDecoder(r.Body)
	request.DisallowUnknownFields()
	err := request.Decode(&note)
	if err != nil {
		writeErr(w, "bad_request", http.StatusBadRequest, err)
		return
	}

	if err = request.Decode(&void); !errors.Is(err, io.EOF) {
		writeErr(w, "bad_request", http.StatusBadRequest, err)
		return
	}

	err = srv.store.Update(id, note.Content)
	if errors.Is(err, storage.ErrInvalidID) {
		writeErr(w, "invalid_id", http.StatusBadRequest, err)
		return
	} else if errors.Is(err, storage.ErrNotFound) {
		writeErr(w, "not_found", http.StatusNotFound, err)
		return
	} else if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (srv *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := srv.store.Delete(id)
	if errors.Is(err, storage.ErrInvalidID) {
		writeErr(w, "invalid_id", http.StatusBadRequest, err)
		return
	} else if errors.Is(err, storage.ErrNotFound) {
		writeErr(w, "not_found", http.StatusNotFound, err)
		return
	} else if err != nil {
		writeErr(w, "internal_server_error", http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeErr(w http.ResponseWriter, errMsg string, code int, err error) {
	log.Println(err)
	response, _ := json.Marshal(httpErr{Error: errMsg})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
