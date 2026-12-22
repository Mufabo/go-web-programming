package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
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

// A tiny but valid GIF image: one transparent pixel.
var gifBytes = []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")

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

func count(t *testing.T, handler http.Handler) int {
	t.Helper()
	body := page(t, handler, "/gifs/1")
	var n int
	if _, err := fmt.Sscanf(body[strings.Index(body, "GifBin (")+len("GifBin ("):], "%d", &n); err != nil {
		t.Fatalf("the page should show the number of images as \"GifBin (N images)\": %v", err)
	}
	return n
}

func uploadGIF(t *testing.T, handler http.Handler) {
	t.Helper()
	response := upload(handler, "/gifs", "pixel.gif", "image/gif", gifBytes)
	if response.Code != http.StatusSeeOther && response.Code != http.StatusFound {
		t.Fatalf("POST /gifs should answer with a redirect, was %d", response.Code)
	}
	if location := response.Header().Get("Location"); location != "/gifs" {
		t.Fatalf("POST /gifs should redirect to /gifs, redirected to %q", location)
	}
}

func TestGifsRedirectsToFirstImage(t *testing.T) {
	response := send(testHandler(t), http.MethodGet, "/gifs", nil)
	if location := response.Header().Get("Location"); location != "/gifs/1" {
		t.Errorf("GET /gifs should redirect to /gifs/1, redirected to %q (status %d)", location, response.Code)
	}
}

func TestEmptyBinShowsZeroImages(t *testing.T) {
	if n := count(t, testHandler(t)); n != 0 {
		t.Errorf("an empty GifBin should show 0 images, shows %d", n)
	}
}

func TestUploadingAGIFIncreasesCount(t *testing.T) {
	handler := testHandler(t)
	for want := 1; want <= 3; want++ {
		uploadGIF(t, handler)
		if n := count(t, handler); n != want {
			t.Fatalf("after %d uploads the page should show %d images, shows %d", want, want, n)
		}
	}
}

func TestOnlyRealGIFsAreStored(t *testing.T) {
	handler := testHandler(t)
	// The browser claims this is a GIF, but it is plain text.
	response := upload(handler, "/gifs", "fake.gif", "image/gif", []byte("aarrggghh, not really a gif"))
	if location := response.Header().Get("Location"); location != "/gifs" {
		t.Errorf("POST /gifs should always redirect to /gifs, redirected to %q", location)
	}
	if n := count(t, handler); n != 0 {
		t.Error("a file that is not a GIF image should not be stored, even if the browser says it is image/gif")
	}
}

func TestPostWithoutFileStoresNothing(t *testing.T) {
	handler := testHandler(t)
	uploadGIF(t, handler)
	// A form that was sent without choosing a file.
	response := send(handler, http.MethodPost, "/gifs", url.Values{})
	if location := response.Header().Get("Location"); location != "/gifs" {
		t.Errorf("POST /gifs without a file should still redirect to /gifs, redirected to %q (status %d)", location, response.Code)
	}
	if n := count(t, handler); n != 1 {
		t.Errorf("a POST without a file should not store anything: the page should show 1 image, shows %d", n)
	}
}

func TestTooLargeImagesAreNotStored(t *testing.T) {
	handler := testHandler(t)
	// A little over 5 MiB that starts like a real GIF image.
	large := append(bytes.Clone(gifBytes), make([]byte, 5<<20+1024)...)
	response := upload(handler, "/gifs", "large.gif", "image/gif", large)
	if location := response.Header().Get("Location"); location != "/gifs" {
		t.Errorf("POST /gifs should always redirect to /gifs, redirected to %q (status %d)", location, response.Code)
	}
	if n := count(t, handler); n != 0 {
		t.Error("an upload of more than 5 MiB should not be stored: limit the body with http.MaxBytesReader")
	}
}

func TestContentIsServedAsGIF(t *testing.T) {
	handler := testHandler(t)
	uploadGIF(t, handler)
	response := send(handler, http.MethodGet, "/gifs/1/content", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /gifs/1/content: status should be 200, was %d", response.Code)
	}
	if ct := response.Header().Get("Content-Type"); ct != "image/gif" {
		t.Errorf("GET /gifs/1/content: Content-Type should be image/gif, was %q", ct)
	}
	if !bytes.Equal(response.Body.Bytes(), gifBytes) {
		t.Error("GET /gifs/1/content should return exactly the bytes that were uploaded")
	}
	if code := send(handler, http.MethodGet, "/gifs/99/content", nil).Code; code != http.StatusNotFound {
		t.Errorf("GET /gifs/99/content: status should be 404 for an image that does not exist, was %d", code)
	}
}

func TestPreviousAndNextLinks(t *testing.T) {
	handler := testHandler(t)
	for range 3 {
		uploadGIF(t, handler)
	}
	first := page(t, handler, "/gifs/1")
	if !strings.Contains(first, `<img src="/gifs/1/content"`) || strings.Contains(first, "Previous") || !strings.Contains(first, `href="/gifs/2"`) {
		t.Error("the page of the first image should show it, link to the next image and have no previous link")
	}
	middle := page(t, handler, "/gifs/2")
	if !strings.Contains(middle, `href="/gifs/1"`) || !strings.Contains(middle, `href="/gifs/3"`) {
		t.Error("the page of the second image should link to the first and the third")
	}
	last := page(t, handler, "/gifs/3")
	if strings.Contains(last, "Next") || !strings.Contains(last, `href="/gifs/2"`) {
		t.Error("the page of the last image should link to the previous image and have no next link")
	}
}
