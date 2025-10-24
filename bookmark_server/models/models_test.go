package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestBookmarkMetadata(t *testing.T) {
	bm := BookmarkMetadata{
		Title:       "Test Title",
		Description: "Test Description",
	}

	if bm.Title != "Test Title" {
		t.Errorf("Expected Title to be 'Test Title', but got %s", bm.Title)
	}
}

func TestBookmark(t *testing.T) {
	bookmark := Bookmark{
		ID:        primitive.NewObjectID(),
		Title:     "Test Bookmark",
		URL:       "http://example.com",
		CreatedAt: time.Now(),
	}

	if bookmark.Title != "Test Bookmark" {
		t.Errorf("Expected Title to be 'Test Bookmark', but got %s", bookmark.Title)
	}
}
