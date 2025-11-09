package repository

import (
	"context"
	"fmt"
	"go-finance/constants"
	"go-finance/db"
	"go-finance/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepositoryI interface {
	New(models.User) (*mongo.InsertOneResult, error)
	FindByEmail(models.User) (*models.User, error)
	UpdatePassword(models.User) (*mongo.SingleResult, error)
	Delete(models.User) (*mongo.SingleResult, error)
}

type userRepository struct {
	db         db.DBI
	collection *mongo.Collection
}

func NewUserRepository(db db.DBI) UserRepositoryI {
	return &userRepository{
		db:         db,
		collection: db.GetCollection(constants.USER_COLLECTION),
	}
}

func (ur *userRepository) New(user models.User) (*mongo.InsertOneResult, error) {
	user.ID = primitive.NewObjectID()
	user.IsActive = true

	res, err := ur.collection.InsertOne(context.Background(), user)
	if err != nil {
		return nil, fmt.Errorf("error creating user: %v", err.Error())
	}

	return res, nil
}
func (ur *userRepository) FindByEmail(user models.User) (*models.User, error) {
	filter := map[string]any{
		"email":    user.Email,
		"isActive": true,
	}

	res := ur.collection.FindOne(context.Background(), filter)
	if err := res.Decode(&user); err != nil {
		if err.Error() == constants.NO_DOCUMENTS {
			return nil, nil
		}
		return nil, fmt.Errorf("error finding user: %v", err.Error())
	}

	return &user, nil
}

func (ur *userRepository) UpdatePassword(user models.User) (*mongo.SingleResult, error) {
	userFilter := map[string]any{
		"email":    user.Email,
		"isActive": true,
	}
	update := bson.M{"$set": bson.M{"password": user.Password}}

	res := ur.collection.FindOneAndUpdate(context.Background(), userFilter, update)
	if res.Err() != nil {
		if res.Err().Error() == constants.NO_DOCUMENTS {
			return nil, nil
		}
		return nil, fmt.Errorf("error updating user password: %v", res.Err().Error())
	}

	return res, nil
}

func (ur *userRepository) Delete(user models.User) (*mongo.SingleResult, error) {
	userFilter := map[string]any{
		"email":    user.Email,
		"isActive": true,
	}
	// Use update operator ($set) when updating fields
	update := bson.M{"$set": bson.M{"isActive": false}}

	res := ur.collection.FindOneAndUpdate(context.Background(), userFilter, update)
	if res.Err() != nil {
		if res.Err().Error() == constants.NO_DOCUMENTS {
			return nil, nil
		}
		return nil, fmt.Errorf("error updating user password: %v", res.Err().Error())
	}

	return res, nil
}
