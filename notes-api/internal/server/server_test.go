// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ilyazhukv/learn-go/notes-api/internal/server"
	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

type test struct {
	name     string
	body     string
	wantCode int
	wantErr  string
}

func TestHandleHealth(t *testing.T) {
	srv := server.New(storage.New())

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	srv.Mux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got: %v; want: %v;", rec.Code, http.StatusOK)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("got: %v; want: %v", rec.Header().Get("Content-Type"), "application/json")
	}

	var status map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	if len(status) != 1 {
		t.Fatalf("got: %v; want: %v;", len(status), 1)
	}

	if status["status"] != "OK" {
		t.Fatalf("got: %v; want: %v;", status["status"], "OK")
	}
}

func TestHandleCreate(t *testing.T) {
	tests := []test{
		{name: "correct_create", body: `{"id":"1","content":"test1"}`, wantCode: http.StatusCreated, wantErr: ""},
		{name: "error_invalid_body", body: `{"2":"test2"}`, wantCode: http.StatusBadRequest, wantErr: "bad_request"},
		{name: "error_double_body", body: `[{"id":"3","content":"test3"},{"id":"4","content":"test4"}]`, wantCode: http.StatusBadRequest, wantErr: "bad_request"},
		{name: "error_invalid_id", body: `{"id":"","content":"test5"}`, wantCode: http.StatusBadRequest, wantErr: "invalid_id"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request := strings.NewReader(tc.body)
			store := storage.New()
			srv := server.New(store)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/notes", request)
			srv.Mux().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got: %v; want: %v;", rec.Code, tc.wantCode)
			}

			if tc.wantErr != "" {
				var errBody map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if errBody["error"] != tc.wantErr {
					t.Errorf("got: %v; want: %v;", errBody["error"], tc.wantErr)
				}
			}
		})
	}
}

func TestHandleCreateErrAlreadyExitsts(t *testing.T) {
	store := storage.New()
	srv := server.New(store)

	rec1 := httptest.NewRecorder()
	request := strings.NewReader(`{"id":"1","content":"test1"}`)
	req := httptest.NewRequest(http.MethodPost, "/notes", request)
	srv.Mux().ServeHTTP(rec1, req)

	rec2 := httptest.NewRecorder()
	request = strings.NewReader(`{"id":"1","content":"test1"}`)
	req = httptest.NewRequest(http.MethodPost, "/notes", request)
	srv.Mux().ServeHTTP(rec2, req)

	if rec1.Code != http.StatusCreated {
		t.Fatalf("got: %v; want: %v;", rec1.Code, http.StatusCreated)
	}

	if rec2.Code != http.StatusConflict {
		t.Fatalf("got: %v; want: %v;", rec2.Code, http.StatusConflict)
	}
}

func TestHandleList(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		store := storage.New()
		srv := server.New(store)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/notes", nil)
		srv.Mux().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got: %v; want: %v;", rec.Code, http.StatusOK)
		}

		var notes []storage.Note
		if err := json.Unmarshal(rec.Body.Bytes(), &notes); err != nil {
			t.Fatalf("got: %v; want: %v;", err, nil)
		}

		if len(notes) != 0 {
			t.Fatalf("got: %v; want: %v;", len(notes), 0)
		}

		if rec.Body.String() != "[]" {
			t.Fatalf("got: %v; want: %v;", rec.Body.String(), "[]")
		}
	})

	t.Run("populated", func(t *testing.T) {
		store := storage.New()
		srv := server.New(store)

		for i := range 4 {
			istr := strconv.Itoa(i)
			if err := store.Create(istr, "test"+istr); err != nil {
				t.Fatalf("got: %v; want: %v;", err, nil)
			}
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/notes", nil)
		srv.Mux().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got: %v; want: %v;", rec.Code, http.StatusOK)
		}

		var notes []storage.Note
		jsonBody := json.NewDecoder(rec.Body)
		jsonBody.DisallowUnknownFields()
		if err := jsonBody.Decode(&notes); err != nil {
			t.Fatalf("got: %v; want: %v;", err, nil)
		}

		if len(notes) != 4 {
			t.Fatalf("got: %v; want: %v;", len(notes), 4)
		}

		seen := make(map[string]bool)

		for _, note := range notes {
			wantContent := "test" + note.ID
			if note.Content != wantContent {
				t.Errorf("got: %v; want: %v;", note.Content, wantContent)
			}

			if !(note.ID >= "0" && note.ID < "4") {
				t.Errorf("got: %v; want: %v;", note.ID, "0..4")
			}

			seen[note.ID] = true
		}

		if len(seen) != 4 {
			t.Fatalf("got: %v; want: %v;", len(seen), 4)
		}
	})
}

func TestGet(t *testing.T) {
	store := storage.New()
	srv := server.New(store)

	for i := range 3 {
		istr := strconv.Itoa(i)
		if err := store.Create(istr, "test"+istr); err != nil {
			t.Fatalf("got: %v; want: %v;", err, nil)
		}
	}

	tests := []test{
		{name: "correct_get_1", body: `{"id":"1","content":"test1"}`, wantCode: http.StatusOK, wantErr: ""},
		{name: "correct_get_2", body: `{"id":"2","content":"test2"}`, wantCode: http.StatusOK, wantErr: ""},
		{name: "error_not_found", body: `{"id":"not_real_id","content":"test3"}`, wantCode: http.StatusNotFound, wantErr: "not_found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var wantNote storage.Note
			if err := json.Unmarshal([]byte(tc.body), &wantNote); err != nil {
				t.Fatalf("got: %v; want: %v;", err, nil)
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/notes/"+wantNote.ID, nil)
			srv.Mux().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got: %v; want: %v;", rec.Code, tc.wantCode)
			}

			if tc.wantErr == "" {
				var gotNote storage.Note
				if err := json.Unmarshal(rec.Body.Bytes(), &gotNote); err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if gotNote.ID != wantNote.ID {
					t.Errorf("got: %v; want: %v;", gotNote.ID, wantNote.ID)
				}

				if gotNote.Content != wantNote.Content {
					t.Errorf("got: %v; want: %v", gotNote.Content, wantNote.Content)
				}
			} else {
				var status map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if status["error"] != tc.wantErr {
					t.Fatalf("got: %v; want: %v;", status["error"], tc.wantErr)
				}
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	store := storage.New()
	srv := server.New(store)

	for i := range 3 {
		istr := strconv.Itoa(i)
		if err := store.Create(istr, "test"+istr); err != nil {
			t.Fatalf("got: %v; want: %v;", err, nil)
		}
	}

	tests := []test{
		{name: "correct_update_1", body: `{"id":"1","content":"test1Update"}`, wantCode: http.StatusNoContent, wantErr: ""},
		{name: "correct_update_2", body: `{"id":"2","content":"test2Update"}`, wantCode: http.StatusNoContent, wantErr: ""},
		{name: "error_not_found", body: `{"id":"not_real_id","content":"test3"}`, wantCode: http.StatusNotFound, wantErr: "not_found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var wantNote storage.Note
			if err := json.Unmarshal([]byte(tc.body), &wantNote); err != nil {
				t.Fatalf("got: %v; want: %v;", err, nil)
			}

			request := strings.NewReader(tc.body)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPut, "/notes/"+wantNote.ID, request)
			srv.Mux().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got: %v; want: %v;", rec.Code, tc.wantCode)
			}

			if tc.wantErr == "" {
				gotNote, err := store.Get(wantNote.ID)
				if err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if gotNote.ID != wantNote.ID {
					t.Errorf("got: %v; want: %v;", gotNote.ID, wantNote.ID)
				}

				if gotNote.Content != wantNote.Content {
					t.Errorf("got: %v; want: %v;", gotNote.Content, wantNote.Content)
				}
			} else {
				var status map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if status["error"] != tc.wantErr {
					t.Errorf("got: %v; want: %v;", status["error"], tc.wantErr)
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	store := storage.New()
	srv := server.New(store)

	request := `{"id":"1","content":"test1"}`
	var wantBody storage.Note

	if err := json.Unmarshal([]byte(request), &wantBody); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	if err := store.Create(wantBody.ID, wantBody.Content); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	tests := []test{
		{name: "correct_delete", body: `{"id":"1","content":"test1"}`, wantCode: http.StatusNoContent, wantErr: ""},
		{name: "error_not_found", body: `{"id":"not_real_id","content":"test2"}`, wantCode: http.StatusNotFound, wantErr: "not_found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var wantNote storage.Note
			if err := json.Unmarshal([]byte(tc.body), &wantNote); err != nil {
				t.Fatalf("got: %v; want: %v;", err, nil)
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/notes/"+wantNote.ID, nil)
			srv.Mux().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got: %v; want: %v;", rec.Code, tc.wantCode)
			}

			if tc.wantErr == "" {
				if _, err := store.Get(wantNote.ID); !errors.Is(err, storage.ErrNotFound) {
					t.Fatalf("got: %v; want: %v;", err, storage.ErrNotFound)
				}
			} else {
				var status map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if status["error"] != tc.wantErr {
					t.Errorf("got: %v; want: %v;", status["error"], tc.wantErr)
				}
			}
		})
	}
}
