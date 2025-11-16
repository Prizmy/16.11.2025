package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
)

type Server struct {
	storage    *Storage
	mu         sync.RWMutex
	activeTasks sync.WaitGroup
}

func NewServer(storage *Storage) *Server {
	return &Server{
		storage: storage,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/check":
		if r.Method == http.MethodPost {
			s.handleCheckLinks(w, r)
		} else {
			http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		}
	case "/report":
		if r.Method == http.MethodPost {
			s.handleGetReport(w, r)
		} else {
			http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		}
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleCheckLinks(w http.ResponseWriter, r *http.Request) {
	var links []string
	
	var requestObj struct {
		Links []string `json:"links"`
	}
	
	bodyBytes := make([]byte, 0)
	if r.Body != nil {
		bodyBytes, _ = io.ReadAll(r.Body)
		r.Body.Close()
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}
	
	if err := json.Unmarshal(bodyBytes, &requestObj); err == nil && len(requestObj.Links) > 0 {
		links = requestObj.Links
	} else {
		if err := json.Unmarshal(bodyBytes, &links); err != nil {
			http.Error(w, "Неверный формат JSON. Ожидается {\"links\": [...]} или [...]", http.StatusBadRequest)
			return
		}
	}
	
	if len(links) == 0 {
		http.Error(w, "Список ссылок пуст", http.StatusBadRequest)
		return
	}
	
	s.activeTasks.Add(1)
	defer s.activeTasks.Done()
	
	linkSet := s.storage.CreateLinkSet(links)
	
	checker := NewChecker()
	results := checker.CheckLinks(links)
	
	s.mu.Lock()
	linkSet.Results = results
	s.storage.LinkSets[linkSet.ID] = linkSet
	s.mu.Unlock()
	
	if err := s.storage.Save(); err != nil {
		log.Printf("Ошибка сохранения: %v", err)
	}
	
	linksMap := make(map[string]string)
	for _, result := range results {
		status := "available"
		if result.Status == "unavailable" {
			status = "not available"
		}
		linksMap[result.URL] = status
	}
	
	response := struct {
		Links    map[string]string `json:"links"`
		LinksNum int               `json:"links_num"`
	}{
		Links:    linksMap,
		LinksNum: linkSet.ID,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleGetReport(w http.ResponseWriter, r *http.Request) {
	var request struct {
		LinksList []int `json:"links_list"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}
	
	if len(request.LinksList) == 0 {
		http.Error(w, "Список номеров пуст", http.StatusBadRequest)
		return
	}
	
	s.activeTasks.Add(1)
	defer s.activeTasks.Done()
	
	s.mu.RLock()
	var reportData []LinkSet
	for _, num := range request.LinksList {
		if linkSet, ok := s.storage.LinkSets[num]; ok {
			reportData = append(reportData, linkSet)
		}
	}
	s.mu.RUnlock()
	
	if len(reportData) == 0 {
		http.Error(w, "Не найдено данных для указанных номеров", http.StatusNotFound)
		return
	}
	
	pdfGenerator := NewPDFGenerator()
	pdfBytes, err := pdfGenerator.GenerateReport(reportData)
	if err != nil {
		http.Error(w, "Ошибка генерации PDF", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdfBytes)
}

func (s *Server) WaitForTasks() {
	s.activeTasks.Wait()
}

