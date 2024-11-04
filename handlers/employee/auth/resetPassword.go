package auth

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func EmployeeResetPassword(ctx context.Context, db *database.DB, input model.ResetPasswordRequestInput) (*model.Response, error) {
	var admin entity.AdminEntity

	adminColl := db.GetCollection("admin")
	employeeColl := db.GetCollection("employee")

	err := adminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}}).Decode(&admin)
	if err == nil {
		message, err := updatePassword(ctx, adminColl, admin, input)
		if err != nil {
			return nil, err 
		}
		return &model.Response{
			Message: message,
		}, nil 
	} else if err != mongo.ErrNoDocuments {
		return nil, gqlerror.Errorf("internal server error while getting admin: %v", err)
	}

	err = employeeColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}, "isDeleted": false}).Decode(&admin)
	if err == nil {
		message, err := updatePassword(ctx, employeeColl, admin, input)
		if err != nil {
			return nil, err
		}
		return &model.Response{
			Message: message,
		}, nil 
	} else if err != mongo.ErrNoDocuments {
		return nil, gqlerror.Errorf("internal server error while getting employee: %v", err)
	}

	return nil, gqlerror.Errorf("no employee or admin found with the provided email")
}

func updatePassword(ctx context.Context, collection *mongo.Collection, admin entity.AdminEntity, input model.ResetPasswordRequestInput) (string, error) {
	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return "", gqlerror.Errorf("failed to hash password: %v", err)
	}

	result, err := collection.UpdateOne(ctx, bson.M{"_id": admin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return "", gqlerror.Errorf("failed to update password: %v", err)
	}
	if result.ModifiedCount == 0 {
		return "", gqlerror.Errorf("no document was modified; maybe the password was the same")
	}

	return "Password updated successfully", nil
}
