package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "go-app3 alive on port 3033\n")
}

func main() {
	http.HandleFunc("/", handler)
	addr := ":3033"
	log.Printf("Starting go-app3 on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
