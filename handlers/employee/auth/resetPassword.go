package auth

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"strings"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func EmployeeResetPassword(ctx context.Context, db *database.DB, input model.ResetPasswordRequestInput) (*model.Response, error) {

	var (
		employeeColl = db.GetCollection("employee")
		employee     entity.EmployeeEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email": smallEmail,
		"isDeleted":       false,
	}

	err := employeeColl.FindOne(ctx, filter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No employee found with the provided email.")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the employee: " + err.Error())
	}

	if input.NewPassword != input.ConfirmPassword {
		return nil, gqlerror.Errorf("password does not match")
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash the password: " + err.Error())
	}

	_, err = employeeColl.UpdateOne(ctx, bson.M{"_id": employee.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update the password in the database: " + err.Error())
	}

	return &model.Response{
		Message: "Password reset successfully",
	}, nil

}
