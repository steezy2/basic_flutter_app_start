package service

import (
	"testing"

	"bookmark-server/models"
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

func TestService_CreateBookmark(t *testing.T) {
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
			}, nil
		},
	}

	service := NewService(mockRepo, mockScraper)

	bookmarkIn := models.BookmarkIngress{
		Title:       "Test Title",
		URL:         "http://example.com",
		Description: "Test Description",
	}

	bookmark, err := service.CreateBookmark(bookmarkIn)
	if err != nil {
		t.Fatalf("CreateBookmark failed: %v", err)
	}

	if bookmark.Title != "Scraped Title" {
		t.Errorf("Expected Title to be 'Scraped Title', but got '%s'", bookmark.Title)
	}
	if bookmark.Description != "Scraped Description" {
		t.Errorf("Expected Description to be 'Scraped Description', but got '%s'", bookmark.Description)
	}
}
