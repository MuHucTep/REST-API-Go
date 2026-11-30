package main

import (
	"fmt"
	"log"
	"net/http"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello world!")
}

func main() {
	http.HandleFunc("/", rootHandler)

	log.Println("Server is starting...")
	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		log.Fatalf("Something went wrong: %v\n", err)
	}
}
