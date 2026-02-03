package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
)

// Define a struct that has the data type for the data
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Freshness int       `json:"freshness"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func main() {
	var err error

	connStr := "user=muriithikibata password=password dbname=momentum sslmode=disable"

	db, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Could not connect to database", err)
	}

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/tasks", getTasks)
	r.Post("/tasks", createTasks)

	r.Patch("/task/{id}", updateTask)
	r.Delete("/deleteTask/{id}", deleteTask)
	// Create Table

	createTable := `CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title TEXT,
		freshness INT
	);`
	//define a route

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Running on port 8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Monmentum API!")

}

func getTasks(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title freshness FROM tasks")

	if err != nil {
		http.Error(w, "Database Error", http.StatusInternalServerError)
		return
	}
	var tasks []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Freshness); err != nil {
			log.Println("An error occured", err)
			continue
		}
		tasks = append(tasks, t)

	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func createTasks(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	sqlStatement := `INSERT INTO tasks (title, freshness) VALUES($1, $2) RETURNING id, title, freshness`

	err := db.QueryRow(sqlStatement, t.Title, 100).Scan(&t.ID, &t.Title, &t.Freshness)

	if err != nil {
		http.Error(w, "Could not Save Task", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	//1 Get the ID
	//2 Convert to integer

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	sqlStatement := `DELETE FROM tasks WHERE id = $1`

	res, err := db.Exec(sqlStatement, id)

	if err != nil {
		http.Error(w, "An Error Occured While Attempting to Delete", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected <= 0 {
		http.Error(w, "Task Not Found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Task Deleted"))
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	//1 Get the ID
	//2 Convert to integer

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	sqlStatement := `DELETE FROM tasks WHERE id = $1`

	res, err := db.Exec(sqlStatement, id)

	if err != nil {
		http.Error(w, "An Error Occured While Attempting to Delete", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected <= 0 {
		http.Error(w, "Task Not Found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Task Deleted"))
}
