package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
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
	handler.ServeHTTP(recorder, request)
	return recorder
}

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

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return newApplication(db).routes()
}

// upload sends a file to target as a multipart/form-data form field named
// "file", the way a browser sends <input type="file" name="file">.
func upload(handler http.Handler, target, filename, contentType string, content []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
	header.Set("Content-Type", contentType)
	part, _ := writer.CreatePart(header)
	part.Write(content)
	writer.Close()

	request := httptest.NewRequest(http.MethodPost, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func uploadFile(t *testing.T, handler http.Handler, name, contentType, content string) {
	t.Helper()
	response := upload(handler, "/files", name, contentType, []byte(content))
	if location := response.Header().Get("Location"); location != "/files" {
		t.Fatalf("POST /files should redirect to /files, redirected to %q (status %d)", location, response.Code)
	}
}

// fileLink finds the address of the file called name on the list page.
func fileLink(t *testing.T, handler http.Handler, name string) string {
	t.Helper()
	match := regexp.MustCompile(`<a href="(/files/\d+)">` + regexp.QuoteMeta(name) + `</a>`).FindStringSubmatch(page(t, handler, "/files"))
	if match == nil {
		t.Fatalf("the file list should link to the file %q", name)
	}
	return match[1]
}

func TestFileListIsShown(t *testing.T) {
	body := page(t, testHandler(t), "/files")
	if !strings.Contains(body, "File manager") || !strings.Contains(body, "No files") {
		t.Error("GET /files should show files.html with an empty list")
	}
}

func TestUploadedFileIsListed(t *testing.T) {
	handler := testHandler(t)
	name := "notes-" + rand.Text()[:6] + ".txt"
	contentType := "text/x-" + strings.ToLower(rand.Text()[:6])
	uploadFile(t, handler, name, contentType, "hello, world")

	body := page(t, handler, "/files")
	for _, want := range []string{name, contentType, "<td>12</td>"} {
		if !strings.Contains(body, want) {
			t.Errorf("the file list should show %q (the name, the content type and the size in bytes)", want)
		}
	}
}

func TestPostWithoutFileIsBadRequest(t *testing.T) {
	handler := testHandler(t)
	// A form that was sent without choosing a file.
	if code := send(handler, http.MethodPost, "/files", url.Values{}).Code; code != http.StatusBadRequest {
		t.Errorf("POST /files without a file: status should be 400, was %d", code)
	}
	if !strings.Contains(page(t, handler, "/files"), "No files") {
		t.Error("a POST without a file should not store anything")
	}
}

func TestTooLargeFileIsBadRequest(t *testing.T) {
	handler := testHandler(t)
	large := make([]byte, 10<<20+1024) // a little over 10 MiB
	response := upload(handler, "/files", "large.bin", "application/octet-stream", large)
	if response.Code != http.StatusBadRequest {
		t.Errorf("POST /files with more than 10 MiB: status should be 400, was %d: limit the body with http.MaxBytesReader", response.Code)
	}
	if strings.Contains(page(t, handler, "/files"), "large.bin") {
		t.Error("a file of more than 10 MiB should not be stored")
	}
}

func TestDownloadReturnsTheFile(t *testing.T) {
	handler := testHandler(t)
	content := "GIF89a" + rand.Text()
	uploadFile(t, handler, "picture.gif", "image/gif", content)

	response := send(handler, http.MethodGet, fileLink(t, handler, "picture.gif"), nil)
	if response.Code != http.StatusOK {
		t.Fatalf("downloading a file: status should be 200, was %d", response.Code)
	}
	if ct := response.Header().Get("Content-Type"); ct != "image/gif" {
		t.Errorf("the Content-Type of the download should be the stored type image/gif, was %q", ct)
	}
	if response.Body.String() != content {
		t.Error("the download should return exactly the uploaded content")
	}
	disposition, params, err := mime.ParseMediaType(response.Header().Get("Content-Disposition"))
	if err != nil || disposition != "attachment" || params["filename"] != "picture.gif" {
		t.Errorf("the download should have the header Content-Disposition: attachment; filename=\"picture.gif\", was %q",
			response.Header().Get("Content-Disposition"))
	}
}

func TestUnknownFileIsNotFound(t *testing.T) {
	handler := testHandler(t)
	for _, target := range []string{"/files/12345", "/files/abc"} {
		if code := send(handler, http.MethodGet, target, nil).Code; code != http.StatusNotFound {
			t.Errorf("GET %s: status should be 404, was %d", target, code)
		}
	}
}

func TestFileCanBeDeleted(t *testing.T) {
	handler := testHandler(t)
	uploadFile(t, handler, "keep.txt", "text/plain", "keep me")
	uploadFile(t, handler, "remove.txt", "text/plain", "remove me")
	link := fileLink(t, handler, "remove.txt")

	submit(t, handler, link+"/delete", url.Values{}, "/files")
	body := page(t, handler, "/files")
	if strings.Contains(body, "remove.txt") || !strings.Contains(body, "keep.txt") {
		t.Error("after deleting remove.txt, only keep.txt should be listed")
	}
	if code := send(handler, http.MethodGet, link, nil).Code; code != http.StatusNotFound {
		t.Errorf("a deleted file should not be downloadable, status was %d", code)
	}
}
