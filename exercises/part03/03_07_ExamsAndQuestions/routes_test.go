package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
//
// The handler gets five seconds to answer. A handler that never answers is
// almost always waiting for the one database connection; without the limit,
// go test would sit silent for ten minutes before giving up.
func send(handler http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(recorder, request)
	}()
	select {
	case <-done:
		return recorder
	case <-time.After(5 * time.Second):
		fmt.Fprintf(os.Stderr, hungMessage, method, target)
		os.Exit(1)
		return nil
	}
}

const hungMessage = `
FAIL: %s %s did not answer within 5 seconds.
The handler is probably waiting for the database connection, which something
else is still holding. There is only one connection. The two usual causes:
  - a query is run inside a "for rows.Next()" loop: read all the rows and
    close them first, then run the next query;
  - inside a transaction, a statement is run with repo.db instead of tx.
`

// page fetches target with GET, checks that the status is 200 and returns the body.
func page(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	response := send(handler, http.MethodGet, target, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status should be 200, was %d", target, response.Code)
	}
	return response.Body.String()
}

// submit posts form to target and checks that the server answers with a
// redirect to redirectTo, as the POST/Redirect/GET pattern requires.
func submit(t *testing.T, handler http.Handler, target string, form url.Values, redirectTo string) {
	t.Helper()
	response := send(handler, http.MethodPost, target, form)
	if response.Code != http.StatusSeeOther && response.Code != http.StatusFound {
		t.Fatalf("POST %s: status should be a redirect (303 See Other), was %d", target, response.Code)
	}
	if location := response.Header().Get("Location"); location != redirectTo {
		t.Fatalf("POST %s: should redirect to %q, redirected to %q", target, redirectTo, location)
	}
}

// testDatabase returns an empty in-memory database that is closed when the test ends.
func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

type question struct{ title, content string }

func addQuestion(t *testing.T, handler http.Handler) question {
	t.Helper()
	q := question{title: "Title " + rand.Text()[:8], content: "Content " + rand.Text()[:8]}
	submit(t, handler, "/questions", url.Values{"title": {q.title}, "content": {q.content}}, "/questions")
	return q
}

func addExam(t *testing.T, handler http.Handler, subject, date string) {
	t.Helper()
	submit(t, handler, "/exams", url.Values{"subject": {subject}, "examDate": {date}}, "/exams")
}

// examLink finds the address of the exam whose subject is given on the exam list.
func examLink(t *testing.T, handler http.Handler, subject string) string {
	t.Helper()
	body := page(t, handler, "/exams")
	match := regexp.MustCompile(`<a href="(/exams/\d+)">` + regexp.QuoteMeta(subject) + ` `).FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("the exam list should link to the exam %q", subject)
	}
	return match[1]
}

func TestQuestionsCanBeAddedAndListed(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	var questions []question
	for range 4 {
		questions = append(questions, addQuestion(t, handler))
	}
	body := page(t, handler, "/questions")
	for _, q := range questions {
		if !strings.Contains(body, q.title) || !strings.Contains(body, q.content) {
			t.Errorf("the question list should show the title %q and the content %q", q.title, q.content)
		}
	}
}

func TestExamsAreListedByDate(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	addExam(t, handler, "Databases", "2027-05-20")
	addExam(t, handler, "Algorithms", "2026-12-01")
	addExam(t, handler, "Networks", "2027-01-15")

	body := page(t, handler, "/exams")
	order := []string{"Algorithms 2026-12-01", "Networks 2027-01-15", "Databases 2027-05-20"}
	var positions []int
	for _, text := range order {
		i := strings.Index(body, text)
		if i < 0 {
			t.Fatalf("the exam list should show %q", text)
		}
		positions = append(positions, i)
	}
	if !slices.IsSorted(positions) {
		t.Error("the exams should be listed in the order of their dates, earliest first")
	}
}

func TestInvalidDateIsRejected(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	code := send(handler, http.MethodPost, "/exams", url.Values{"subject": {"Chemistry"}, "examDate": {"next tuesday"}}).Code
	if code != http.StatusBadRequest {
		t.Errorf("an exam with an invalid date should be answered with 400, was %d", code)
	}
	if body := page(t, handler, "/exams"); strings.Contains(body, "Chemistry") {
		t.Error("an exam with an invalid date should not be saved")
	}
}

func TestQuestionCanBeAddedToExam(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	q := addQuestion(t, handler)
	addExam(t, handler, "Physics", "2027-03-03")
	link := examLink(t, handler, "Physics")

	body := page(t, handler, link)
	if !strings.Contains(body, "Physics 2027-03-03") {
		t.Error("the exam page should show the subject and the date of the exam")
	}
	if !strings.Contains(body, q.title) {
		t.Error("the exam page should offer every question for adding")
	}
	if strings.Contains(body, q.content) {
		t.Error("the content of a question should be shown only after it has been added to the exam")
	}

	questionID := regexp.MustCompile(link + `/questions/(\d+)"`).FindStringSubmatch(body)
	if questionID == nil {
		t.Fatal("the exam page should have a form for adding the question")
	}
	target := link + "/questions/" + questionID[1]
	submit(t, handler, target, url.Values{}, link)
	submit(t, handler, target, url.Values{}, link) // adding twice must not break anything

	body = page(t, handler, link)
	if n := strings.Count(body, q.content); n != 1 {
		t.Errorf("after adding the question, the exam page should show its content once, shows it %d times", n)
	}
}

func TestQuestionCanBelongToManyExams(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	q := addQuestion(t, handler)
	addExam(t, handler, "Biology", "2027-02-02")
	addExam(t, handler, "Geology", "2027-02-03")

	for _, subject := range []string{"Biology", "Geology"} {
		link := examLink(t, handler, subject)
		questionID := regexp.MustCompile(link + `/questions/(\d+)"`).FindStringSubmatch(page(t, handler, link))
		if questionID == nil {
			t.Fatal("the exam page should have a form for adding the question")
		}
		submit(t, handler, link+"/questions/"+questionID[1], url.Values{}, link)
	}
	for _, subject := range []string{"Biology", "Geology"} {
		if body := page(t, handler, examLink(t, handler, subject)); !strings.Contains(body, q.content) {
			t.Errorf("the question should belong to the exam %s", subject)
		}
	}
}

func TestUnknownExamIsNotFound(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	for _, target := range []string{"/exams/12345", "/exams/abc"} {
		if code := send(handler, http.MethodGet, target, nil).Code; code != http.StatusNotFound {
			t.Errorf("GET %s: status should be 404, was %d", target, code)
		}
	}
}

func TestAddingWhatDoesNotExistIsNotFound(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	addQuestion(t, handler)
	addExam(t, handler, "History", "2027-04-04")
	link := examLink(t, handler, "History")
	questionID := regexp.MustCompile(link + `/questions/(\d+)"`).FindStringSubmatch(page(t, handler, link))
	if questionID == nil {
		t.Fatal("the exam page should have a form for adding the question")
	}
	submit(t, handler, link+"/questions/"+questionID[1], url.Values{}, link) // a valid pair works

	// Both ids are part of the address, so an id that matches nothing is 404.
	for _, target := range []string{
		link + "/questions/12345",
		"/exams/12345/questions/" + questionID[1],
		link + "/questions/abc",
	} {
		if code := send(handler, http.MethodPost, target, url.Values{}).Code; code != http.StatusNotFound {
			t.Errorf("POST %s: status should be 404, was %d", target, code)
		}
	}
}
