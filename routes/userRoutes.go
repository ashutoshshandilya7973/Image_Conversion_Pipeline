package routes

import (
	"net/http"
	"Image_Conversion_Pipeline/handler"
)

func UserRoute(mux *http.ServeMux){
     mux.HandleFunc("/user",handler.UserHandler)
}