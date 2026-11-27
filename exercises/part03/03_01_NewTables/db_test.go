package main

import (
	"database/sql"
	"testing"
)

func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatalf("openDatabase failed. Is the SQL in schema valid? %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func TestHasTableStudent(t *testing.T) {
	mustExec(t, testDatabase(t), "SELECT id, first_name, last_name FROM student")
}

func TestHasTableCourse(t *testing.T) {
	mustExec(t, testDatabase(t), "SELECT id, name FROM course")
}

func TestHasTableEnrollment(t *testing.T) {
	mustExec(t, testDatabase(t), "SELECT student_id, course_id FROM enrollment")
}

func TestIdsAreGenerated(t *testing.T) {
	db := testDatabase(t)
	result, err := db.Exec("INSERT INTO student (first_name, last_name) VALUES ('Ada', 'Lovelace')")
	if err != nil {
		t.Fatal(err)
	}
	if id, _ := result.LastInsertId(); id < 1 {
		t.Error("the database should give a new student an id automatically")
	}
}

func TestEnrollmentReferencesStudentAndCourse(t *testing.T) {
	db := testDatabase(t)
	mustExec(t, db, "INSERT INTO student (id, first_name, last_name) VALUES (1, 'Ada', 'Lovelace')")
	mustExec(t, db, "INSERT INTO course (id, name) VALUES (1, 'Web Server Programming')")
	mustExec(t, db, "INSERT INTO enrollment (student_id, course_id) VALUES (1, 1)")

	if _, err := db.Exec("INSERT INTO enrollment (student_id, course_id) VALUES (99, 1)"); err == nil {
		t.Error("enrollment.student_id should be a foreign key to student: adding an enrollment for a student that does not exist should fail")
	}
	if _, err := db.Exec("INSERT INTO enrollment (student_id, course_id) VALUES (1, 99)"); err == nil {
		t.Error("enrollment.course_id should be a foreign key to course: adding an enrollment to a course that does not exist should fail")
	}
}

func TestStudentCanEnrollOnlyOnce(t *testing.T) {
	db := testDatabase(t)
	mustExec(t, db, "INSERT INTO student (id, first_name, last_name) VALUES (1, 'Ada', 'Lovelace')")
	mustExec(t, db, "INSERT INTO course (id, name) VALUES (1, 'Web Server Programming')")
	mustExec(t, db, "INSERT INTO enrollment (student_id, course_id) VALUES (1, 1)")
	if _, err := db.Exec("INSERT INTO enrollment (student_id, course_id) VALUES (1, 1)"); err == nil {
		t.Error("the same student should not be able to enroll in the same course twice: make (student_id, course_id) the primary key")
	}
}
