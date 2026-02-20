package routes

import (
	"net/http"
)


func SetupRoutes() *http.ServeMux{
   mux:= http.NewServeMux()

   UserRoute(mux)
   return mux
}