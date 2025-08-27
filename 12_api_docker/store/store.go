package store

import (
	"sync"

	"github.com/example/go_training/12_api_docker/models"
)

type Store struct {
	mu   sync.Mutex
	data map[int]models.Msg
	seq  int
}

func New() *Store {
	return &Store{data: make(map[int]models.Msg), seq: 1}
}

func (s *Store) Create(m models.Msg) models.StoredMsg {
	s.mu.Lock()
	id := s.seq
	s.seq++
	s.data[id] = m
	s.mu.Unlock()
	return models.StoredMsg{ID: id, Message: m.Message}
}

func (s *Store) List() []models.StoredMsg {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.StoredMsg, 0, len(s.data))
	for id, m := range s.data {
		out = append(out, models.StoredMsg{ID: id, Message: m.Message})
	}
	return out
}

func (s *Store) Get(id int) (models.StoredMsg, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.data[id]
	if !ok {
		return models.StoredMsg{}, false
	}
	return models.StoredMsg{ID: id, Message: m.Message}, true
}

func (s *Store) Update(id int, m models.Msg) (models.StoredMsg, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return models.StoredMsg{}, false
	}
	s.data[id] = m
	return models.StoredMsg{ID: id, Message: m.Message}, true
}
