package handler

import (
	"fmt"
	"net/http"
)

func UserHandler(w http.ResponseWriter,r *http.Request){
    fmt.Println("welcome to the user handler")
	w.Write([]byte("user created"))
}