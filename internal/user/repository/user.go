package repository

import (
	"context"
	"dapr-tutorial/internal/user/model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (bson.ObjectID, error)
	GetUser(ctx context.Context, id bson.ObjectID) (*model.User, error)
	UpdateUser(ctx context.Context, id bson.ObjectID, update bson.M) error
	DeleteUser(ctx context.Context, id bson.ObjectID) error
	ListUsers(ctx context.Context) ([]*model.User, error)
}

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

func (r *userRepository) CreateUser(ctx context.Context, user *model.User) (bson.ObjectID, error) {
	now := time.Now().Unix()
	user.CreatedAt = now
	user.UpdatedAt = now
	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return bson.ObjectID{}, err
	}
	id := result.InsertedID.(bson.ObjectID)
	return id, nil
}

func (r *userRepository) GetUser(ctx context.Context, id bson.ObjectID) (*model.User, error) {
	var user model.User

	filter := bson.M{"_id": id}
	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, id bson.ObjectID, update bson.M) error {
	filter := bson.M{"_id": id}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err

}

func (r *userRepository) DeleteUser(ctx context.Context, id bson.ObjectID) error {
	filter := bson.M{"_id": id}
	_, err := r.collection.DeleteOne(ctx, filter)
	return err
}

func (r *userRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []*model.User
	for cursor.Next(ctx) {
		var user model.User
		if err := cursor.Decode(&user); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil
}
