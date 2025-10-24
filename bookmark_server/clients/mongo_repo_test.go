package clients

import (
	"testing"
	"time"

	"bookmark-server/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestMongoRepo_CreateBookmark(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.Close()

	mt.Run("success", func(mt *mtest.T) {
		repo := &MongoRepo{collection: mt.Coll}
		bookmark := models.Bookmark{
			Title: "Test Bookmark",
			URL:   "http://example.com",
		}

		mt.AddMockResponses(mtest.CreateSuccessResponse())

		result, err := repo.CreateBookmark(bookmark)
		if err != nil {
			t.Errorf("CreateBookmark failed: %v", err)
		}
		if result.InsertedID == nil {
			t.Errorf("Expected InsertedID, got nil")
		}
	})
}

func TestMongoRepo_GetBookmarks(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.Close()

	mt.Run("success", func(mt *mtest.T) {
		repo := &MongoRepo{collection: mt.Coll}
		expectedBookmarks := []models.Bookmark{
			{ID: primitive.NewObjectID(), Title: "Bookmark 1", URL: "http://test1.com", CreatedAt: time.Now()},
			{ID: primitive.NewObjectID(), Title: "Bookmark 2", URL: "http://test2.com", CreatedAt: time.Now()},
		}

		first := mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: expectedBookmarks[0].ID},
			{Key: "title", Value: expectedBookmarks[0].Title},
			{Key: "url", Value: expectedBookmarks[0].URL},
			{Key: "createdAt", Value: expectedBookmarks[0].CreatedAt},
		})
		second := mtest.CreateCursorResponse(1, "foo.bar", mtest.NextBatch, bson.D{
			{Key: "_id", Value: expectedBookmarks[1].ID},
			{Key: "title", Value: expectedBookmarks[1].Title},
			{Key: "url", Value: expectedBookmarks[1].URL},
			{Key: "createdAt", Value: expectedBookmarks[1].CreatedAt},
		})
		killCursors := mtest.CreateCursorResponse(0, "foo.bar", mtest.NextBatch)
		mt.AddMockResponses(first, second, killCursors)

		bookmarks, err := repo.GetBookmarks()
		if err != nil {
			t.Errorf("GetBookmarks failed: %v", err)
		}
		if len(bookmarks) != 2 {
			t.Errorf("Expected 2 bookmarks, got %d", len(bookmarks))
		}
	})
}
