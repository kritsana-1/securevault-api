// by Kritsana Phromlao start 05/12/69
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// User data structure
type User struct {
	ID int `json:"id"`
	Username string `json:"username"`
	Balance int `json:"balance"`
}

// In memory simulated data
var users = []User{
	{ID: 1, Username: "admin", Balance: 1000000},
	{ID: 2, Username: "user", Balance: 500},
}

func main (){
	// chack server status
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "running",
			"service": "securevault-api",
		})
	})
	// user data retrieval route
	http.HandleFunc("/user", func(w http.ResponseWriter, r*http.Request){
		username := r.URL.Query().Get("username")
		for _, u := range users {
			if u.Username == username {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(u)
				return
			}
		}
		http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
	})

	fmt.Println("Servere ruuning on http.localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}