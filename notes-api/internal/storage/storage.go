// Copyright (c) 2026 Hayes
// SPDX-License-Identifier: MIT

package storage

import (
	"errors"
	"sync"
)

var (
	ErrAlreadyExists = errors.New("already_exists")
	ErrInvalidID     = errors.New("invalid_id")
	ErrNotFound      = errors.New("not_found")
)

type Note struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type Storage struct {
	mu    sync.RWMutex
	store map[string]Note
}

func New() *Storage {
	return &Storage{store: make(map[string]Note)}
}

func (s *Storage) Create(id, content string) error {
	if id == "" {
		return ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.store[id]; exists {
		return ErrAlreadyExists
	}

	s.store[id] = Note{ID: id, Content: content}

	return nil
}

func (s *Storage) List() []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()

	notes := make([]Note, 0, len(s.store))

	for _, note := range s.store {
		notes = append(notes, note)
	}

	return notes
}

func (s *Storage) Get(id string) (*Note, error) {
	if id == "" {
		return nil, ErrInvalidID
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	note, exists := s.store[id]
	if !exists {
		return nil, ErrNotFound
	}

	return &note, nil
}

func (s *Storage) Update(id, content string) error {
	if id == "" {
		return ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	note, exists := s.store[id]
	if !exists {
		return ErrNotFound
	}

	note.Content = content
	s.store[id] = note

	return nil
}

func (s *Storage) Delete(id string) error {
	if id == "" {
		return ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.store[id]; !exists {
		return ErrNotFound
	}

	delete(s.store, id)

	return nil
}
