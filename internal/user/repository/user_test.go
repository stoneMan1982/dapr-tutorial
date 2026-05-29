package repository

import (
	"context"
	"dapr-tutorial/internal/user/model"
	"dapr-tutorial/pkg/config"
	mgo "dapr-tutorial/pkg/db/mongo"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func setupMongo(t *testing.T) (*mgo.Mongo, func()) {
	ctx := context.Background()
	container, err := mongodb.Run(ctx, "mongo:7.0.34-jammy")
	if err != nil {
		t.Fatal(err)
	}

	mongoURI, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatal(err)
	}

	cfg := config.MongoConfig{
		MongoURI:      mongoURI,
		Database:      "testdb",
		Username:      "",
		Password:      "",
		MaxPoolSize:   10,
		MinPoolSize:   5,
		MaxConnecting: 5,
	}

	m, err := mgo.NewMongo(cfg)
	if err != nil {
		t.Fatal(err)
	}

	cleanup := func() {
		_ = m.Disconnect()
		_ = container.Terminate(context.Background())
	}

	return m, cleanup
}

func TestUserRepository(t *testing.T) {
	m, cleanup := setupMongo(t)
	defer cleanup()
	repo := NewUserRepository(m.Database())

	user := &model.User{
		Name:  "John Doe",
		Email: "john.doe@example.com",
	}
	id, err := repo.CreateUser(context.Background(), user)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)

	fetchedUser, err := repo.GetUser(context.Background(), id)
	assert.NoError(t, err)
	assert.Equal(t, user.Name, fetchedUser.Name)
	assert.Equal(t, user.Email, fetchedUser.Email)

	update := bson.M{}
	update["name"] = "Jane Doe"
	err = repo.UpdateUser(context.Background(), id, update)
	assert.NoError(t, err)
	updatedUser, err := repo.GetUser(context.Background(), id)
	assert.NoError(t, err)
	assert.Equal(t, "Jane Doe", updatedUser.Name)
}

func TestListUsers(t *testing.T) {
	m, cleanup := setupMongo(t)
	defer cleanup()
	repo := NewUserRepository(m.Database())
	users := []*model.User{
		{Name: "Alice", Email: "alice@example.com"},
		{Name: "Bob", Email: "bob@example.com"},
	}
	for _, user := range users {
		_, err := repo.CreateUser(context.Background(), user)
		assert.NoError(t, err)
	}
	fetchedUsers, err := repo.ListUsers(context.Background(), model.UserListQuery{})
	assert.NoError(t, err)
	assert.Len(t, fetchedUsers.Users, len(users))
	assert.Empty(t, fetchedUsers.NextCursor)
}

func TestListUsersKeysetPagination(t *testing.T) {
	m, cleanup := setupMongo(t)
	defer cleanup()
	repo := NewUserRepository(m.Database())

	users := []*model.User{
		{Name: "Alice", Email: "alice@example.com"},
		{Name: "Bob", Email: "bob@example.com"},
		{Name: "Carl", Email: "carl@example.com"},
	}

	var ids []string
	for _, user := range users {
		id, err := repo.CreateUser(context.Background(), user)
		assert.NoError(t, err)
		ids = append(ids, id)
	}

	firstPage, err := repo.ListUsers(context.Background(), model.UserListQuery{Limit: 2})
	assert.NoError(t, err)
	assert.Len(t, firstPage.Users, 2)
	assert.NotEmpty(t, firstPage.NextCursor)

	secondPage, err := repo.ListUsers(context.Background(), model.UserListQuery{Limit: 2, AfterID: firstPage.NextCursor})
	assert.NoError(t, err)
	assert.Len(t, secondPage.Users, 1)
	assert.Empty(t, secondPage.NextCursor)
	assert.Equal(t, ids[2], secondPage.Users[0].ID.Hex())
}

func TestListUsersInvalidCursor(t *testing.T) {
	m, cleanup := setupMongo(t)
	defer cleanup()
	repo := NewUserRepository(m.Database())

	_, err := repo.ListUsers(context.Background(), model.UserListQuery{AfterID: "bad-id"})
	assert.Error(t, err)
}

