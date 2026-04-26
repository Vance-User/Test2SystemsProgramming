package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"feedback-api/internal/data"
)

type Application struct {
	Feedbacks data.FeedbackModel
}

// CREATE
func (app *Application) CreateFeedback(w http.ResponseWriter, r *http.Request) {
	var input data.Feedback
	json.NewDecoder(r.Body).Decode(&input)

	app.Feedbacks.Insert(&input)
	json.NewEncoder(w).Encode(input)
}

// GET ALL
func (app *Application) GetAllFeedback(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetAll()
	json.NewEncoder(w).Encode(data)
}

// UPDATE
func (app *Application) UpdateFeedback(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var input data.Feedback
	json.NewDecoder(r.Body).Decode(&input)

	input.ID = id
	app.Feedbacks.Update(&input)

	json.NewEncoder(w).Encode(input)
}

// DELETE
func (app *Application) DeleteFeedback(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	app.Feedbacks.Delete(id)

	w.Write([]byte("Deleted"))
}

// FILTER HANDLERS
func (app *Application) GetNames(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetNames()
	json.NewEncoder(w).Encode(data)
}

func (app *Application) GetEmails(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetEmails()
	json.NewEncoder(w).Encode(data)
}

func (app *Application) GetSubjects(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetSubjects()
	json.NewEncoder(w).Encode(data)
}

func (app *Application) GetMessages(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetMessages()
	json.NewEncoder(w).Encode(data)
}