package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	// Add the repositories here
}

func newApplication(db *sql.DB) *application {
	return &application{}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/exams", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /exams", app.listExams)
	mux.HandleFunc("POST /exams", app.createExam)
	mux.HandleFunc("GET /exams/{id}", app.showExam)
	mux.HandleFunc("POST /exams/{examID}/questions/{questionID}", app.addQuestionToExam)
	mux.HandleFunc("GET /questions", app.listQuestions)
	mux.HandleFunc("POST /questions", app.createQuestion)
	return mux
}

// listExams shows exams.html with all exams, ordered by date.
func (app *application) listExams(w http.ResponseWriter, r *http.Request) {
	render(w, "exams.html", []Exam(nil))
}

// createExam saves an exam with the subject and date (YYYY-MM-DD) from the form.
func (app *application) createExam(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/exams", http.StatusSeeOther)
}

// showExam shows exam.html with one exam, its questions and all questions.
func (app *application) showExam(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

// addQuestionToExam adds an existing question to an existing exam.
func (app *application) addQuestionToExam(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/exams/"+r.PathValue("examID"), http.StatusSeeOther)
}

// listQuestions shows questions.html with all questions.
func (app *application) listQuestions(w http.ResponseWriter, r *http.Request) {
	render(w, "questions.html", []Question(nil))
}

// createQuestion saves a question with the title and content from the form.
func (app *application) createQuestion(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/questions", http.StatusSeeOther)
}
