package service

import (
	"encoding/json"
	"io"
	"log"
	"time"

	"bookmark-server/models"
	"go.mongodb.org/mongo-driver/mongo"
)

// Service handles the business logic for the bookmark application.
type Service struct {
	repo           models.BookmarkRepository
	scrapingClient models.Scraper
}

// NewService creates a new service with the given repository.
func NewService(repo models.BookmarkRepository, scrapingClient models.Scraper) *Service {
	return &Service{repo: repo, scrapingClient: scrapingClient}
}

// CreateBookmark creates a new bookmark.
func (s *Service) CreateBookmark(bookmarkIn models.BookmarkIngress) (*models.Bookmark, error) {
	bookmark := models.Bookmark{
		Title:       bookmarkIn.Title,
		URL:         bookmarkIn.URL,
		Description: bookmarkIn.Description,
		CreatedAt:   time.Now(),
	}

	metadata, err := s.scrapingClient.Scrape(bookmark.URL)
	if err != nil {
		log.Printf("Failed to scrape URL %s: %v", bookmark.URL, err)
		// Don't fail the whole operation, just log the error
	} else {
		bookmark.Context = metadata
		if metadata.Description != "" {
			bookmark.Description = metadata.Description
		}
		if metadata.Title != "" {
			bookmark.Title = metadata.Title
		}
	}

	_, err = s.repo.CreateBookmark(bookmark)
	if err != nil {
		return nil, err
	}
	return &bookmark, nil
}

// GetBookmarks retrieves all bookmarks.
func (s *Service) GetBookmarks() ([]models.Bookmark, error) {
	return s.repo.GetBookmarks()
}

// SearchBookmarks searches for bookmarks.
func (s *Service) SearchBookmarks(query string) ([]models.Bookmark, error) {
	return s.repo.SearchBookmarks(query)
}

// AiSearchBookmarks performs an AI-powered search on bookmarks.
func (s *Service) AiSearchBookmarks(query string) ([]models.Bookmark, error) {
	bookmarks, err := s.repo.GetBookmarks()
	if err != nil {
		return nil, err
	}

	// Construct the prompt for the Gemini API
	prompt := "You are an AI-powered search engine for bookmarks. Given the following list of bookmarks and a search query, your task is to return a JSON array of the bookmarks that best match the query. The JSON array should only contain the bookmarks that are relevant to the query.\n\nBookmarks:\n"

	bookmarksJSON, err := json.Marshal(bookmarks)
	if err != nil {
		return nil, err
	}

	prompt += string(bookmarksJSON)

	prompt += "\n\nQuery:\n" + query + "\n\nResponse:\n"

	log.Printf("Prompt: %s", prompt)

	// This is where the call to the Gemini API would go.
	// For now, we will just return a dummy response.
	if len(bookmarks) > 0 {
		return []models.Bookmark{bookmarks[0]}, nil
	}

	return []models.Bookmark{}, nil
}

// BulkUploadBookmarks parses an Instagram data export file and creates bookmarks in bulk.
func (s *Service) BulkUploadBookmarks(file io.Reader) (*mongo.InsertManyResult, error) {
	decoder := json.NewDecoder(file)
	var data models.InstagramData
	if err := decoder.Decode(&data); err != nil {
		return nil, err
	}

	var bookmarks []models.Bookmark
	for _, media := range data.SavedMedia {
		for _, item := range media.StringMapData {
			bookmark := models.Bookmark{
				Title:     item.Value,
				URL:       item.Href,
				CreatedAt: time.Unix(item.Timestamp, 0),
			}
			bookmarks = append(bookmarks, bookmark)
		}
	}

	return s.repo.CreateBookmarks(bookmarks)
}
