package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Counter to track number of requests (with thread safety)
var (
	requestCount int
	mutex        sync.Mutex
)

// Handler for the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Increment request counter safely
	mutex.Lock()
	requestCount++
	currentCount := requestCount
	mutex.Unlock()

	// Get current time
	currentTime := time.Now().Format("2006-01-02 15:04:05")

	// Send response
	fmt.Fprintf(w, "🚀 Welcome to Go Web Server!\n\n")
	fmt.Fprintf(w, "Time: %s\n", currentTime)
	fmt.Fprintf(w, "Total Requests: %d\n", currentCount)
	fmt.Fprintf(w, "\nTry visiting /hello or /about\n")
}

// Handler for personalized greeting
func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Guest"
	}

	// Simulate some processing with goroutine
	done := make(chan bool)
	go func() {
		time.Sleep(100 * time.Millisecond) // Simulate work
		done <- true
	}()
	<-done // Wait for goroutine to complete

	fmt.Fprintf(w, "👋 Hello, %s!\n\n", name)
	fmt.Fprintf(w, "This response was generated using Go's concurrency features.\n")
}

// Handler for about page
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "📖 About This Server\n\n")
	fmt.Fprintf(w, "Language: Go (Golang)\n")
	fmt.Fprintf(w, "Features: HTTP Server, Concurrency, Routing\n")
	fmt.Fprintf(w, "Created: 2024\n")
}

func main() {
	// Register route handlers
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/about", aboutHandler)

	// Server configuration
	port := ":8080"
	fmt.Printf("🌐 Server starting on http://localhost%s\n", port)
	fmt.Println("Press Ctrl+C to stop the server")

	// Start the server
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}