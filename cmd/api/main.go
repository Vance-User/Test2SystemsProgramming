package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"

	"feedback-api/internal/data"
	"feedback-api/internal/handlers"
	"feedback-api/internal/middleware"
)

func main() {

	dsn := "postgres://codespace@/feedbackdb?host=/var/run/postgresql&sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	app := &handlers.Application{
		Feedbacks: data.FeedbackModel{DB: db},
	}

	r := chi.NewRouter()
	r.Use(middleware.EnableCORS)

	// API ROUTES
	r.Post("/feedback", app.CreateFeedback)
	r.Get("/feedback", app.GetAllFeedback)
	r.Put("/feedback/{id}", app.UpdateFeedback)
	r.Delete("/feedback/{id}", app.DeleteFeedback)

	r.Get("/feedback/names", app.GetNames)
	r.Get("/feedback/emails", app.GetEmails)
	r.Get("/feedback/subjects", app.GetSubjects)
	r.Get("/feedback/messages", app.GetMessages)

	// SERVE UI
	fs := http.FileServer(http.Dir("./ui"))
	r.Handle("/*", fs)

	log.Println("Server running on :4000")
	log.Fatal(http.ListenAndServe(":4000", r))
}