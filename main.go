package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	_ "github.com/lib/pq"
)
 
// Define a struct that has the data type for the data
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title`
	Freshness int       `json:"freshness"`
	CreatedAt time.Time `json:"created_at"`
}




func main() {
	var err error

	connStr := "user=postgres password=password dbname=momentum sslmode=disable"


	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}


	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Could not connect to database")
	}

	// Create Table

	createTable := `CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY
		title TEXT
		freshness INT
	);`
	//define a route
	
	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal(nil)
	}


}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Monmentum API!")

}

func getTasks(w http.ResponseWriter, r *http.Request) {
	tasks := []Todo{
		{ID: 1, Title: "Buy Milk", Freshness: 100, CreatedAt: time.Now()},
		{ID: 2, Title: "Finish Go Tutorial", Freshness: 90, CreatedAt: time.Now()},
	}

	// Set the header
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}
