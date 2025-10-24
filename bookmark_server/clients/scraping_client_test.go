package clients

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScrape(t *testing.T) {
	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
			<html>
				<head>
					<title>Test Title</title>
					<meta name="description" content="Test Description">
				</head>
				<body>
					<h1>Hello, world!</h1>
				</body>
			</html>
		`))
	}))
	defer server.Close()

	// Create a new ScrapingClient
	client := NewScrapingClient()

	// Scrape the mock server's URL
	metadata, err := client.Scrape(server.URL)
	if err != nil {
		t.Fatalf("Scrape failed: %v", err)
	}

	// Check the metadata
	if metadata.Title != "Test Title" {
		t.Errorf("Expected Title to be 'Test Title', but got '%s'", metadata.Title)
	}
	if metadata.Description != "Test Description" {
		t.Errorf("Expected Description to be 'Test Description', but got '%s'", metadata.Description)
	}
}
