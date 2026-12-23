package server_test

import (
	"encoding/json"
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
		{ name: "correct_create", body: `{"id":"1","content":"test1"}`, wantCode: http.StatusCreated, wantErr: "" },
		{ name: "error_invalid_body", body: `{"2":"test2"}`, wantCode: http.StatusBadRequest, wantErr: "bad_request"},
		{ name: "error_double_body", body: `[{"id":"3","content":"test3"},{"id":"4","content":"test4"}]`, wantCode: http.StatusBadRequest, wantErr: "bad_request" },
		{ name: "error_invalid_id", body: `{"id":"","content":"test5"}`, wantCode: http.StatusBadRequest, wantErr: "invalid_id" },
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
			if err := store.Create(istr, "test" + istr); err != nil {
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
