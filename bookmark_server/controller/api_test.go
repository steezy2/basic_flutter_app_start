package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bookmark-server/models"
	"bookmark-server/service"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// MockBookmarkRepository is a mock of BookmarkRepository
type MockBookmarkRepository struct {
	CreateBookmarkFunc  func(models.Bookmark) (*mongo.InsertOneResult, error)
	GetBookmarksFunc    func() ([]models.Bookmark, error)
	SearchBookmarksFunc func(string) ([]models.Bookmark, error)
	CreateBookmarksFunc func([]models.Bookmark) (*mongo.InsertManyResult, error)
}

func (m *MockBookmarkRepository) CreateBookmark(b models.Bookmark) (*mongo.InsertOneResult, error) {
	return m.CreateBookmarkFunc(b)
}
func (m *MockBookmarkRepository) GetBookmarks() ([]models.Bookmark, error) {
	return m.GetBookmarksFunc()
}
func (m *MockBookmarkRepository) SearchBookmarks(q string) ([]models.Bookmark, error) {
	return m.SearchBookmarksFunc(q)
}
func (m *MockBookmarkRepository) CreateBookmarks(b []models.Bookmark) (*mongo.InsertManyResult, error) {
	return m.CreateBookmarksFunc(b)
}

// MockScraper is a mock of Scraper
type MockScraper struct {
	ScrapeFunc func(string) (*models.BookmarkMetadata, error)
}

func (m *MockScraper) Scrape(url string) (*models.BookmarkMetadata, error) {
	return m.ScrapeFunc(url)
}

func TestAPIServer_CreateBookmark(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := &MockBookmarkRepository{
		CreateBookmarkFunc: func(b models.Bookmark) (*mongo.InsertOneResult, error) {
			return &mongo.InsertOneResult{}, nil
		},
	}
	mockScraper := &MockScraper{
		ScrapeFunc: func(url string) (*models.BookmarkMetadata, error) {
			return &models.BookmarkMetadata{
					Title:       "Scraped Title",
					Description: "Scraped Description",
				},
				nil
		},
	}
	mockService := service.NewService(mockRepo, mockScraper)

	server := NewAPIServer(mockService)

	bookmarkIn := models.BookmarkIngress{
		Title:       "Test Title",
		URL:         "http://example.com",
		Description: "Test Description",
	}
	body, _ := json.Marshal(bookmarkIn)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/bookmarks/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, but got %d", http.StatusCreated, w.Code)
	}
}
