package main

import (
	"fmt"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello welcome to the server")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", home)
	http.ListenAndServe(":8000", mux)
}
