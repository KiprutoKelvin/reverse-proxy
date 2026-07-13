package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World from the backend you made a %s request and the path was %s", r.Method, r.URL.Path)
	})

	addr := ":3001"
	fmt.Printf("backend server listening on %s\n", addr)
	http.ListenAndServe(addr, nil)
}
