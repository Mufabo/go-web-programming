package main

import (
	"time"
)

type Exam struct {
	ID        int64
	Subject   string
	Date      time.Time
	Questions []Question // the questions of the exam
}

type Question struct {
	ID      int64
	Title   string
	Content string
}

// examPage is the data of the template exam.html: one exam with its
// questions, and all questions that can be added to it.
type examPage struct {
	Exam      Exam
	Questions []Question
}

// Write the repositories for exams and questions here, or in files of
// their own.
