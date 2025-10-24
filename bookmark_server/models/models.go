package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// BookmarkMetadata holds the extracted metadata from a URL.
type BookmarkMetadata struct {
	Title          string
	Description    string
	Images         []string
	Videos         []string
	Favicons       []string
	SiteName       string
	OpenGraphOther interface{}
	Fullresult     interface{}
}

// BookmarkIngress represents a bookmark entry
type BookmarkIngress struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

// Bookmark represents a bookmark entry in the database
type Bookmark struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Title       string             `bson:"title" json:"title"`
	URL         string             `bson:"url" json:"url"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	Tags        []string           `bson:"tags,omitempty" json:"tags,omitempty"`
	Context     interface{}        `bson:"context,omitempty" json:"context,omitempty"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}

// InstagramData represents the structure of the Instagram JSON export.
type InstagramData struct {
	SavedMedia []struct {
		StringMapData []struct {
			Href      string `json:"href"`
			Value     string `json:"value"`
			Timestamp int64  `json:"timestamp"`
		} `json:"string_map_data"`
	} `json:"saved_media"`
}

// AiSearchRequest represents the request body for an AI search
type AiSearchRequest struct {
	Query string `json:"query"`
}
