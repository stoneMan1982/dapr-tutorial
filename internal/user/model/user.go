package model

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID    bson.ObjectID `bson:"_id,omitempty"`
	Name  string        `bson:"name"`
	Email string        `bson:"email"`

	CreatedAt int64 `bson:"createdAt"`
	UpdatedAt int64 `bson:"updatedAt"`
}

// UserListQuery is storage-agnostic query input for listing users.
type UserListQuery struct {
	Name   string
	Email  string
	Limit  int64
	// AfterID is a cursor token (last seen user ID hex) for keyset pagination.
	AfterID string
}

// UserListResult is a storage-agnostic paginated user list.
type UserListResult struct {
	Users      []*User
	NextCursor string
}

