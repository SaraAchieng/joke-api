package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type Joke struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var jokes []Joke

func loadJokes() {
	file, err := os.Open("jokes.json")
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("⚠️ jokes.json not found, creating new one...")
			jokes = []Joke{}
			saveJokes()
			return
		}
		log.Fatalf("Error opening jokes.json: %v", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("Error reading jokes.json: %v", err)
	}

	if len(data) == 0 {
		jokes = []Joke{}
		return
	}

	err = json.Unmarshal(data, &jokes)
	if err != nil {
		log.Fatalf("Error parsing jokes.json: %v", err)
	}

	fmt.Printf("✅ Loaded %d jokes from jokes.json\n", len(jokes))
}

func saveJokes() {
	data, err := json.MarshalIndent(jokes, "", "  ")
	if err != nil {
		log.Printf("Error encoding jokes: %v", err)
		return
	}

	err = os.WriteFile("jokes.json", data, 0644)
	if err != nil {
		log.Printf("Error saving jokes.json: %v", err)
	}
}

func getAllJokes(w http.ResponseWriter, _  *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jokes)
}

func getRandomJoke(w http.ResponseWriter, r *http.Request) {
	if len(jokes) == 0 {
		http.Error(w, "No jokes available", http.StatusNotFound)
		return
	}
	
	randomIndex := rand.Intn(len(jokes))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jokes[randomIndex])
}

func addJoke(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newJoke Joke
	err := json.NewDecoder(r.Body).Decode(&newJoke)
	if err != nil || newJoke.Text == "" {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	newJoke.ID = len(jokes) + 1
	jokes = append(jokes, newJoke)
	saveJokes()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newJoke)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	loadJokes()

	http.HandleFunc("/jokes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getAllJokes(w, r)
		case http.MethodPost:
			addJoke(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/jokes/random", getRandomJoke)

	fmt.Println("🚀 Joke API is running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
