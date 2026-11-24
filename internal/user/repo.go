package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repo struct {
	UserColl *mongo.Collection
}

func GetRepo(db *mongo.Database) *Repo {

	return &Repo{
		UserColl: db.Collection("users"),
	}
}

func (repo *Repo) CreateUser(ctx context.Context, user User) (User, error) {
	res, err := repo.UserColl.InsertOne(ctx, user)
	if err != nil {
		return User{}, fmt.Errorf("User could not be created: %w", err)
	}
	id, ok := res.InsertedID.(bson.ObjectID)

	if !ok {
		return User{}, fmt.Errorf("User could not be inserted")
	}
	user.ID = id
	return user, nil
}

func (repo *Repo) FindUserByEmail(ctx context.Context, email string) (User, error) {

	email = strings.ToLower(strings.TrimSpace(email))
	filter := bson.M{"email": email}
	var user User
	err := repo.UserColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, mongo.ErrNoDocuments
		}
		return User{}, fmt.Errorf("User could not be found: %w", err)
	}
	return user, nil
}
