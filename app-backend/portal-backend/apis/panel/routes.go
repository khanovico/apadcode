package panel

import (
	"github.com/gorilla/mux"
)

func RegisterRoutes(router *mux.Router) {
	api := router.PathPrefix("/api/v1/panel").Subrouter()
	api.HandleFunc("/evaluate/{roomName}", EvaluateTranscript).Methods("POST")
	api.HandleFunc("/transcript/{roomName}", GetTranscript).Methods("GET")
	api.HandleFunc("/room/{roomName}", DeleteRoom).Methods("DELETE")
	api.HandleFunc("/run", RunCode).Methods("POST")
}
