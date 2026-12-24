// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package storage_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/ilyazhukv/learn-go/notes-api/internal/storage"
)

type test struct {
	name    string
	id      string
	content string
	want    error
}

func TestCreate(t *testing.T) {
	tests := []test{
		{name: "correct_first_create", id: "1", content: "test1", want: nil},
		{name: "correct_second_create", id: "2", content: "test2", want: nil},
		{name: "error_invalid_id", id: "", content: "test3", want: storage.ErrInvalidID},
		{name: "error_invalid_id", id: "", content: "test4", want: storage.ErrInvalidID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := storage.New()
			err := s.Create(tc.id, tc.content)
			if tc.want == nil && err != nil {
				t.Fatalf("got: %v; want %v;", err, tc.want)
			} else if !errors.Is(err, tc.want) {
				t.Errorf("got %v; want %v;", err, tc.want)
			}
		})
	}
}

func TestCreateErrAlreadyExists(t *testing.T) {
	s := storage.New()
	if err := s.Create("1", "test1"); err != nil {
		t.Fatalf("got: %v, want: %v;", err, nil)
	}

	if err := s.Create("1", "test2"); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("got: %v, want: %v;", err, storage.ErrAlreadyExists)
	}
}

func TestList(t *testing.T) {
	s := storage.New()
	for i := range 5 {
		istr := strconv.Itoa(i)
		if err := s.Create(istr, "test"+istr); err != nil {
			t.Fatalf("got: %v, want: %v;", err, nil)
		}
	}

	notes := s.List()

	if len(notes) != 5 {
		t.Fatalf("got: %v; wantLen: %v;", len(notes), 5)
	}

	seen := make(map[string]bool)

	for _, note := range notes {
		wantContent := "test" + note.ID
		if note.Content != wantContent {
			t.Errorf("got: %v; want: %v;", note.Content, wantContent)
		}

		if !(note.ID >= "0" && note.ID < "5") {
			t.Errorf("got: %v; want: %v;", note.ID, "0..4")
		}

		seen[note.ID] = true
	}

	if len(seen) != 5 {
		t.Fatalf("got: %v; want: %v;", len(seen), 5)
	}
}

func TestGet(t *testing.T) {
	s := storage.New()
	for i := range 3 {
		istr := strconv.Itoa(i)
		if err := s.Create(istr, "test"+istr); err != nil {
			t.Fatalf("got: %v, want: %v;", err, nil)
		}
	}

	tests := []test{
		{name: "correct_content0", id: "0", content: "test0", want: nil},
		{name: "correct_content1", id: "1", content: "test1", want: nil},
		{name: "correct_content2", id: "2", content: "test2", want: nil},
		{name: "error_not_found", id: "3", content: "test5", want: storage.ErrNotFound},
		{name: "error_invalid_id", id: "", content: "test6", want: storage.ErrInvalidID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			note, err := s.Get(tc.id)
			if tc.want == nil && err != nil {
				t.Fatalf("got: %v; want: %v;", err, tc.want)
			} else if !errors.Is(err, tc.want) {
				t.Errorf("got: %v; want: %v;", err, tc.want)
			}

			if tc.want != nil && note == nil {
				return
			} else if tc.want == nil && note != nil && !(note.ID == tc.id && note.Content == tc.content) {
				t.Errorf("gotID: %v; wantID: %v;", note.ID, tc.id)
				t.Errorf("gotContent: %v; wantContent: %v;", note.Content, tc.content)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	s := storage.New()
	if err := s.Create("1", "test1"); err != nil {
		t.Fatalf("got: %v; want: %v;", err, nil)
	}

	tests := []test{
		{name: "correct_update", id: "1", content: "testUpdate", want: nil},
		{name: "error_invalid_id", id: "", content: "testInvalidId", want: storage.ErrInvalidID},
		{name: "error_not_found", id: "2", content: "testNotFound", want: storage.ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := s.Update(tc.id, tc.content)

			if tc.want == nil && err == nil {
				note, err := s.Get(tc.id)
				if err != nil {
					t.Fatalf("got: %v; want: %v;", err, nil)
				}

				if note.Content != tc.content {
					t.Errorf("got: %v; want: %v;", note.Content, tc.content)
				}
			} else if !errors.Is(err, tc.want) {
				t.Errorf("got: %v; want: %v;", err, tc.want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	s := storage.New()
	if err := s.Create("1", "test1"); err != nil {
		t.Fatalf("got: %v; want: %v", err, nil)
	}

	tests := []test{
		{name: "correct_delete", id: "1", content: "", want: nil},
		{name: "error_invalid_id", id: "", content: "", want: storage.ErrInvalidID},
		{name: "error_not_found", id: "not_realy_key", content: "", want: storage.ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := s.Delete(tc.id)

			if tc.want == nil && err == nil {
				_, err := s.Get(tc.id)
				if !errors.Is(err, storage.ErrNotFound) {
					t.Fatalf("got: %v; want: %v;", err, storage.ErrNotFound)
				}
			}

			if !errors.Is(err, tc.want) {
				t.Errorf("got: %v; want: %v;", err, tc.want)
			}
		})
	}
}
