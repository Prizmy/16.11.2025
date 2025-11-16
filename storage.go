package main

import (
	"encoding/json"
	"os"
	"sync"
)

type LinkSet struct {
	ID      int          `json:"id"`
	Links   []string     `json:"links"`
	Results []LinkResult `json:"results"`
}

type LinkResult struct {
	URL    string `json:"url"`
	Status string `json:"status"`
}

type Storage struct {
	LinkSets map[int]LinkSet `json:"link_sets"`
	NextID   int              `json:"next_id"`
	mu       sync.RWMutex
	filename string
}

func NewStorage(filename string) *Storage {
	return &Storage{
		LinkSets: make(map[int]LinkSet),
		NextID:   1,
		filename: filename,
	}
}

func (s *Storage) CreateLinkSet(links []string) LinkSet {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	linkSet := LinkSet{
		ID:    s.NextID,
		Links: links,
	}
	
	s.NextID++
	return linkSet
}

func (s *Storage) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	file, err := os.Open(s.filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()
	
	decoder := json.NewDecoder(file)
	return decoder.Decode(s)
}

func (s *Storage) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	file, err := os.Create(s.filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(s)
}

