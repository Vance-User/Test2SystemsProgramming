package handlers

import (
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

	err := readJSON(w, r, &input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err = app.Feedbacks.Insert(&input)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	writeJSON(w, http.StatusCreated, input)
}

// GET ALL
func (app *Application) GetAllFeedback(w http.ResponseWriter, r *http.Request) {
	data, err := app.Feedbacks.GetAll()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	writeJSON(w, http.StatusOK, data)
}

// UPDATE
func (app *Application) UpdateFeedback(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var input data.Feedback

	err := readJSON(w, r, &input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	input.ID = id

	err = app.Feedbacks.Update(&input)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	writeJSON(w, http.StatusOK, input)
}

// DELETE
func (app *Application) DeleteFeedback(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	err := app.Feedbacks.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Deleted"})
}

// FILTERS
func (app *Application) GetNames(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetNames()
	writeJSON(w, http.StatusOK, data)
}

func (app *Application) GetEmails(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetEmails()
	writeJSON(w, http.StatusOK, data)
}

func (app *Application) GetSubjects(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetSubjects()
	writeJSON(w, http.StatusOK, data)
}

func (app *Application) GetMessages(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Feedbacks.GetMessages()
	writeJSON(w, http.StatusOK, data)
}