package main

// File is the information about a stored file that the list page shows.
// The content itself is fetched only when the file is downloaded.
type File struct {
	ID          int64
	Name        string
	ContentType string
	Size        int64
}

// Write the repository for files here.
