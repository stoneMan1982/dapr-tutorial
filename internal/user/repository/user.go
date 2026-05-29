package repository

import (
	"context"
	"dapr-tutorial/internal/user/model"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (string, error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, id string, update bson.M) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, query model.UserListQuery) (*model.UserListResult, error)
}

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

func (r *userRepository) CreateUser(ctx context.Context, user *model.User) (string, error) {
	now := time.Now().Unix()
	user.CreatedAt = now
	user.UpdatedAt = now
	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return "", err
	}
	id := result.InsertedID.(bson.ObjectID).Hex()
	return id, nil
}

func (r *userRepository) GetUser(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}
	filter := bson.M{"_id": objectID}
	err = r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, id string, update bson.M) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user ID")
	}
	filter := bson.M{"_id": objectID}
	update["updatedAt"] = time.Now().Unix()
	update = bson.M{"$set": update}
	_, err = r.collection.UpdateOne(ctx, filter, update)
	return err

}

func (r *userRepository) DeleteUser(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user ID")
	}
	filter := bson.M{"_id": objectID}
	_, err = r.collection.DeleteOne(ctx, filter)
	return err
}

func (r *userRepository) ListUsers(ctx context.Context, query model.UserListQuery) (*model.UserListResult, error) {
	filter := bson.M{}
	if query.Name != "" {
		filter["name"] = query.Name
	}
	if query.Email != "" {
		filter["email"] = query.Email
	}
	if query.AfterID != "" {
		afterID, err := bson.ObjectIDFromHex(query.AfterID)
		if err != nil {
			return nil, fmt.Errorf("invalid AfterID: %w", err)
		}
		filter["_id"] = bson.M{"$gt": afterID}
	}

	findOpts := options.Find()
	findOpts.SetSort(bson.D{{Key: "_id", Value: 1}})
	if query.Limit > 0 {
		findOpts.SetLimit(query.Limit + 1)
	}

	users, err := r.listUsersWithOptions(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}

	result := &model.UserListResult{Users: users}
	if query.Limit > 0 && int64(len(users)) > query.Limit {
		last := users[query.Limit-1]
		result.NextCursor = last.ID.Hex()
		result.Users = users[:query.Limit]
	}

	return result, nil
}

func (r *userRepository) listUsersWithOptions(ctx context.Context, filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*model.User, error) {
	cursor, err := r.collection.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cursor.Close(ctx) }()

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
