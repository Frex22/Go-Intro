package main

import (
    "fmt"
    "net/http"
    "time"
)

func main() {
    // Create a simple HTTP server
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/time", timeHandler)
    
    fmt.Println("Starting Go web server on http://localhost:8080")
    fmt.Println("Visit http://localhost:8080 or http://localhost:8080/time")
    fmt.Println("Press Ctrl+C to stop the server")
    
    // Start the server
    if err := http.ListenAndServe(":8080", nil); err != nil {
        fmt.Printf("Server failed to start: %v\n", err)
    }
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "<h1>Hello from Go!</h1>")
    fmt.Fprintf(w, "<p>This is a simple Go web server running on Go 1.24.7</p>")
    fmt.Fprintf(w, "<p>Visit <a href='/time'>/time</a> to see current time</p>")
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
    currentTime := time.Now().Format("2006-01-02 15:04:05")
    fmt.Fprintf(w, "<h1>Current Time</h1>")
    fmt.Fprintf(w, "<p>%s</p>", currentTime)
    fmt.Fprintf(w, "<a href='/'>Back to home</a>")
}