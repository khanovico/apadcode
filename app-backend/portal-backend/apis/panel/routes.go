package panel

import (
	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
)

func RegisterRoutes(router *mux.Router) {
	api := router.PathPrefix("/api/v1/panel").Subrouter()
	api.Use(middlewares.RequireCandidateInvite)
	api.HandleFunc("/join", Join).Methods("POST")
	api.HandleFunc("/evaluate/{roomName}", EvaluateTranscript).Methods("POST")
	api.HandleFunc("/transcript/{roomName}", GetTranscript).Methods("GET")
	api.HandleFunc("/room/{roomName}", DeleteRoom).Methods("DELETE")
	api.HandleFunc("/room/{roomName}/problem", UpdateRoomProblem).Methods("POST")
	api.HandleFunc("/run", RunCode).Methods("POST")
	api.HandleFunc("/feedback", SubmitExperienceFeedback).Methods("POST")
}
