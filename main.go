package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	_ "modernc.org/sqlite"
)

type Item struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Expiry   string `json:"expiry"`
}

var db *sql.DB

func main() {
	initializeDatabase()
	defer db.Close()

	http.HandleFunc("/api/items", handleItems)   
	http.HandleFunc("/api/items/", handleItem)  

	fmt.Println("--------------------------------------------------")
	fmt.Println("RESERVE BACKEND: Database-Oriented CRUD Server")
	fmt.Println("Server running on: http://localhost:8080")
	fmt.Println("--------------------------------------------------")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func initializeDatabase() {
	var err error
	db, err = sql.Open("sqlite", "items.db")
	if err != nil {
		log.Fatalf("Fatal: Could not connect to SQLite: %v", err)
	}
	schema := `CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		expiry TEXT
	)`
	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Fatal: Schema setup failed: %v", err)
	}
}

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func handleItems(w http.ResponseWriter, r *http.Request) {
	enableCors(w)
	if r.Method == "OPTIONS" { return }
	switch r.Method {
	case "GET":
		log.Println("SQL: Fetching records...")
		rows, err := db.Query("SELECT id, name, expiry FROM items")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var items []Item
		for rows.Next() {
			var it Item
			rows.Scan(&it.ID, &it.Name, &it.Expiry)
			items = append(items, it)
		}
		json.NewEncoder(w).Encode(items)

	case "POST":
		var it Item
		json.NewDecoder(r.Body).Decode(&it)
		log.Printf("SQL: Creating item '%s'...", it.Name)
		res, err := db.Exec("INSERT INTO items (name, expiry) VALUES (?, ?)", it.Name, it.Expiry)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		id, _ := res.LastInsertId()
		it.ID = int(id)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(it)
	}
}

func handleItem(w http.ResponseWriter, r *http.Request) {
	enableCors(w)
	if r.Method == "OPTIONS" { return }
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/items/"))

	switch r.Method {
	case "PUT":
		var it Item
		json.NewDecoder(r.Body).Decode(&it)
		log.Printf("SQL: Updating ID %d (%s)...", id, it.Name)
		db.Exec("UPDATE items SET name = ?, expiry = ? WHERE id = ?", it.Name, it.Expiry, id)
		it.ID = id
		json.NewEncoder(w).Encode(it)

	case "DELETE":
		log.Printf("SQL: Deleting ID %d...", id)
		db.Exec("DELETE FROM items WHERE id = ?", id)
		w.WriteHeader(http.StatusNoContent)
	}
}
