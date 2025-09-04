package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Item struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var (
	mu     sync.Mutex
	items  = make(map[int64]Item)
	nextID int64 = 1
)

func main() {
	http.HandleFunc("/api/items", itemsHandler) // GET, POST, OPTIONS
	http.HandleFunc("/api/items/", itemHandler) // PUT, DELETE, OPTIONS

	// Serve frontend static files from "../frontend"
	fs := http.FileServer(http.Dir("../frontend"))
	http.Handle("/", fs)

	addr := ":8080"
	log.Printf("Starting server at http://localhost%s ...", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// Basic CORS helper
func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	switch r.Method {
	case http.MethodGet:
		handleListItems(w, r)
	case http.MethodPost:
		handleCreateItem(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func itemHandler(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	// Expect path: /api/items/{id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}
	idStr := parts[2]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		handleUpdateItem(w, r, id)
	case http.MethodDelete:
		handleDeleteItem(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleListItems(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	// Convert map to slice
	list := make([]Item, 0, len(items))
	for _, it := range items {
		list = append(list, it)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(payload.Title) == "" {
		http.Error(w, "Title required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	id := nextID
	nextID++
	item := Item{ID: id, Title: payload.Title, Description: payload.Description}
	items[id] = item
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func handleUpdateItem(w http.ResponseWriter, r *http.Request, id int64) {
	var payload struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(payload.Title) == "" {
		http.Error(w, "Title required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()
	_, ok := items[id]
	if !ok {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	items[id] = Item{ID: id, Title: payload.Title, Description: payload.Description}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items[id])
}

func handleDeleteItem(w http.ResponseWriter, r *http.Request, id int64) {
	mu.Lock()
	defer mu.Unlock()
	_, ok := items[id]
	if !ok {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	delete(items, id)
	w.WriteHeader(http.StatusNoContent)
}
