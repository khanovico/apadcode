package members

import "github.com/gorilla/mux"

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/members", listMembersHandler).Methods("GET")
}
