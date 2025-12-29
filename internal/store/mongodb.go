package store

import (
	"context"

	"github.com/dsooraj/url-shortener/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoStore struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewMongoStore(uri string) (*MongoStore, error) {
	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(context.Background(), nil); err != nil {
		return nil, err
	}

	collection := client.Database("urlshortener").Collection("urls")
	return &MongoStore{client: client, collection: collection}, nil
}

func (m *MongoStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	_, err := m.collection.InsertOne(ctx, shortURL)
	return err
}

func (m *MongoStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	var shortURL model.ShortURL
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&shortURL)
	if err == mongo.ErrNoDocuments {
		return model.ShortURL{}, ErrNotFound
	}
	return shortURL, err
}

func (m *MongoStore) Close() error {
	return m.client.Disconnect(context.Background())
}
