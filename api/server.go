package api

import (
	"encoding/json"
	"net/http"

	"game-engine/engine"
)

type Server struct {
	Eng *engine.GameEngine
}

func NewServer(e *engine.GameEngine) *Server {
	return &Server{Eng: e}
}

func (s *Server) Start() {
	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}

		var sub engine.Submission
		if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
			w.WriteHeader(400)
			return
		}

		s.Eng.Input <- sub
		w.WriteHeader(202)
	})

	go http.ListenAndServe(":8080", nil)
}
