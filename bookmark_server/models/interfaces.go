package models

import "go.mongodb.org/mongo-driver/mongo"

// BookmarkRepository defines the interface for bookmark persistence.
type BookmarkRepository interface {
	CreateBookmark(Bookmark) (*mongo.InsertOneResult, error)
	GetBookmarks() ([]Bookmark, error)
	SearchBookmarks(string) ([]Bookmark, error)
	CreateBookmarks([]Bookmark) (*mongo.InsertManyResult, error)
}

// Scraper defines the interface for a web scraper.
type Scraper interface {
	Scrape(string) (*BookmarkMetadata, error)
}
