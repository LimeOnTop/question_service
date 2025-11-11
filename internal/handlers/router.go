package handlers

import (
	"log"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

// NewRouter uses standard net/http without external routers.
// Paths:
// - /questions/
// - /questions/{id}
// - /questions/{id}/answers/
// - /answers/{id}
func NewRouter(db *gorm.DB, l *log.Logger) http.Handler {
	mux := http.NewServeMux()
	qh := &QuestionsHandler{db: db, log: l}
	ah := &AnswersHandler{db: db, log: l}

	mux.HandleFunc("/questions/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/questions/")
		switch {
		case trimmed == "" || trimmed == "/":
			switch r.Method {
			case http.MethodGet:
				qh.ListQuestions(w, r)
			case http.MethodPost:
				qh.CreateQuestion(w, r)
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
			return
		default:
			// could be {id} or {id}/answers/
			parts := strings.Split(strings.TrimSuffix(trimmed, "/"), "/")
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					qh.GetQuestion(w, r, parts[0])
				case http.MethodDelete:
					qh.DeleteQuestion(w, r, parts[0])
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
				return
			}
			if len(parts) == 2 && parts[1] == "answers" {
				if r.Method == http.MethodPost {
					ah.CreateAnswer(w, r, parts[0])
					return
				}
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}
	})

	mux.HandleFunc("/answers/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/answers/")
		id := strings.TrimSuffix(trimmed, "/")
		if id == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
			ah.GetAnswer(w, r, id)
		case http.MethodDelete:
			ah.DeleteAnswer(w, r, id)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	return mux
}
