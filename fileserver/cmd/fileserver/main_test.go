package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type test struct {
	name       string
	path       string
	wantBody   []byte
	wantStatus int
}

func TestHandle(t *testing.T) {
	tests := []test{
		{name: "correct_file_hello", path: "/hello.txt", wantBody: []byte("hello, world"), wantStatus: http.StatusOK},
		{name: "correct_file_empty", path: "/empty.txt", wantBody: []byte{}, wantStatus: http.StatusOK},
		{name: "correct_file_elf", path: "/elf", wantBody: []byte{0x7f, 'E', 'L', 'F', '0'}, wantStatus: http.StatusOK},
		{name: "correct_dir_sub", path: "/sub/", wantBody: nil, wantStatus: http.StatusOK},
		{name: "correct_file_sub_test", path: "/sub/test.txt", wantBody: []byte("test"), wantStatus: http.StatusOK},
		{name: "error_file_no_read", path: "/no_read.txt", wantBody: nil, wantStatus: http.StatusForbidden},
		{name: "error_dir_no_read", path: "/no_read/", wantBody: nil, wantStatus: http.StatusForbidden},
		{name: "error_not_found", path: "/not_real.txt", wantBody: nil, wantStatus: http.StatusNotFound},
		{name: "error_suffix", path: "/sub", wantBody: nil, wantStatus: http.StatusPermanentRedirect},
	}

	tmp := setupTestDir(t)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			handle(rec, req, tmp)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got: %v; want: %v;", rec.Code, tc.wantStatus)
			}

			if tc.wantBody != nil && !bytes.Equal(rec.Body.Bytes(), tc.wantBody) {
				t.Errorf("got: %v; want: %v;", rec.Body.Bytes(), tc.wantBody)
			}
		})
	}
}

func setupTestDir(t *testing.T) string {
	t.Helper()

	tmp := t.TempDir()

	file_hello := filepath.Join(tmp, "hello.txt")
	if err := os.WriteFile(file_hello, []byte("hello, world"), 0644); err != nil {
		t.Fatalf("got: %v; want %v;", err, nil)
	}

	file_empty := filepath.Join(tmp, "empty.txt")
	if err := os.WriteFile(file_empty, []byte{}, 0644); err != nil {
		t.Fatalf("got:%v; want: %v;", err, nil)
	}

	file_elf := filepath.Join(tmp, "elf")
	if err := os.WriteFile(file_elf, []byte{0x7f, 'E', 'L', 'F', '0'}, 0644); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	dir := filepath.Join(tmp, "sub")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	sub_file_test := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(sub_file_test, []byte("test"), 0644); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	file_no_read := filepath.Join(tmp, "no_read.txt")
	if err := os.WriteFile(file_no_read, []byte("no read"), 0644); err != nil {
		t.Fatalf("got:%v; want: %v;", err, nil)
	}

	if err := os.Chmod(file_no_read, 0000); err != nil {
		t.Fatalf("got:%v; want: %v;", err, nil)
	}

	dir_no_read := filepath.Join(tmp, "no_read")
	if err := os.MkdirAll(dir_no_read, 0755); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	if err := os.Chmod(dir_no_read, 0000); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	return tmp
}
