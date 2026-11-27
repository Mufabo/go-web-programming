package main

// Todo is one row of the todo table.
type Todo struct {
	ID      int64
	Name    string
	Checked int // how many times the page of the task has been viewed
}

// Write the todoRepository type and its methods here.
