package clients

import (
	"context"
	"log"
	"os"
	"time"

	"bookmark-server/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoRepo holds the database collection
type MongoRepo struct {
	collection *mongo.Collection
}

// NewMongoRepo creates a new repository and connects to the database
func NewMongoRepo() (*MongoRepo, error) {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("MONGO_URI environment variable not set")
	}

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, err
	}

	dbName := "rememberly"
	collectionName := "bookmarks"
	db := client.Database(dbName)
	log.Printf("Connected to MongoDB and using database '%s'", dbName)

	// Check if the collection exists
	collections, err := db.ListCollectionNames(context.Background(), bson.M{"name": collectionName})
	if err != nil {
		return nil, err
	}

	collectionExists := false
	for _, name := range collections {
		if name == collectionName {
			collectionExists = true
			break
		}
	}

	if !collectionExists {
		log.Printf("Collection '%s' does not exist, creating it...", collectionName)
		err := db.CreateCollection(context.Background(), collectionName)
		if err != nil {
			return nil, err
		}
		log.Printf("Collection '%s' created successfully.", collectionName)
	} else {
		log.Printf("Collection '%s' already exists.", collectionName)
	}

	collection := db.Collection(collectionName)

	return &MongoRepo{collection: collection}, nil
}

// CreateBookmark creates a new bookmark in the database
func (r *MongoRepo) CreateBookmark(bookmark models.Bookmark) (*mongo.InsertOneResult, error) {
	bookmark.ID = primitive.NewObjectID()
	bookmark.CreatedAt = time.Now()
	return r.collection.InsertOne(context.Background(), bookmark)
}

// GetBookmarks retrieves all bookmarks from the database
func (r *MongoRepo) GetBookmarks() ([]models.Bookmark, error) {
	var bookmarks []models.Bookmark
	cursor, err := r.collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	if err = cursor.All(context.Background(), &bookmarks); err != nil {
		return nil, err
	}
	return bookmarks, nil
}

// SearchBookmarks searches for bookmarks in the database
func (r *MongoRepo) SearchBookmarks(query string) ([]models.Bookmark, error) {
	filter := bson.M{
		"$text": bson.M{
			"$search": query,
		},
	}

	var bookmarks []models.Bookmark
	cursor, err := r.collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	if err = cursor.All(context.Background(), &bookmarks); err != nil {
		return nil, err
	}
	return bookmarks, nil
}

// CreateBookmarks creates multiple new bookmarks in the database.
func (r *MongoRepo) CreateBookmarks(bookmarks []models.Bookmark) (*mongo.InsertManyResult, error) {
	var docs []interface{}
	for _, bookmark := range bookmarks {
		bookmark.ID = primitive.NewObjectID()
		bookmark.CreatedAt = time.Now()
		docs = append(docs, bookmark)
	}
	return r.collection.InsertMany(context.Background(), docs)
}

var _ models.BookmarkRepository = (*MongoRepo)(nil)
