package main

import (
	"Image_Conversion_Pipeline/routes"
	"fmt"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello welcome to the server")
}

func main() {
	router:= routes.SetupRoutes()
	http.ListenAndServe(":8000", router)
}
