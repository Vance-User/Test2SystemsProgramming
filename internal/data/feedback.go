package data

import (
	"database/sql"
	"time"
)

type Feedback struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type FeedbackModel struct {
	DB *sql.DB
}

// CREATE
func (m FeedbackModel) Insert(f *Feedback) error {
	query := `
	INSERT INTO feedback (name, email, subject, message)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at`

	return m.DB.QueryRow(query, f.Name, f.Email, f.Subject, f.Message).
		Scan(&f.ID, &f.CreatedAt)
}

// GET ALL
func (m FeedbackModel) GetAll() ([]Feedback, error) {
	rows, err := m.DB.Query("SELECT * FROM feedback")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Feedback

	for rows.Next() {
		var f Feedback
		rows.Scan(&f.ID, &f.Name, &f.Email, &f.Subject, &f.Message, &f.CreatedAt)
		list = append(list, f)
	}

	return list, nil
}

// UPDATE
func (m FeedbackModel) Update(f *Feedback) error {
	query := `
	UPDATE feedback 
	SET name=$1, email=$2, subject=$3, message=$4
	WHERE id=$5`

	_, err := m.DB.Exec(query, f.Name, f.Email, f.Subject, f.Message, f.ID)
	return err
}

// DELETE
func (m FeedbackModel) Delete(id int) error {
	_, err := m.DB.Exec("DELETE FROM feedback WHERE id=$1", id)
	return err
}

// FILTERS
func (m FeedbackModel) GetNames() ([]string, error) {
	rows, _ := m.DB.Query("SELECT name FROM feedback")
	defer rows.Close()

	var list []string
	for rows.Next() {
		var val string
		rows.Scan(&val)
		list = append(list, val)
	}
	return list, nil
}

func (m FeedbackModel) GetEmails() ([]string, error) {
	rows, _ := m.DB.Query("SELECT email FROM feedback")
	defer rows.Close()

	var list []string
	for rows.Next() {
		var val string
		rows.Scan(&val)
		list = append(list, val)
	}
	return list, nil
}

func (m FeedbackModel) GetSubjects() ([]string, error) {
	rows, _ := m.DB.Query("SELECT subject FROM feedback")
	defer rows.Close()

	var list []string
	for rows.Next() {
		var val string
		rows.Scan(&val)
		list = append(list, val)
	}
	return list, nil
}

func (m FeedbackModel) GetMessages() ([]string, error) {
	rows, _ := m.DB.Query("SELECT message FROM feedback")
	defer rows.Close()

	var list []string
	for rows.Next() {
		var val string
		rows.Scan(&val)
		list = append(list, val)
	}
	return list, nil
}