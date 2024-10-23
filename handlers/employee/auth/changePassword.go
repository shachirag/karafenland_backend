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
	"golang.org/x/crypto/bcrypt"
)

func EmployeeChangePassword(ctx context.Context, db *database.DB, input model.ChangePasswordRequestInput) (*model.Response, error) {

	var (
		employeeColl = db.GetCollection("employee")
		employee     entity.EmployeeEntity
	)

	employeeData, err := utils.ExtractEmployeeFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id": employeeData.Id,
	}

	err = employeeColl.FindOne(ctx, filter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("employee not found")
		}
		return nil, gqlerror.Errorf("Error finding employee")
	}

	
	if input.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(employee.Password), []byte(input.CurrentPassword))
		if err != nil {
			return nil, gqlerror.Errorf("Current Password is Incorrect")
		}
	}

	if input.NewPassword != input.ConfirmPassword {
		return nil, gqlerror.Errorf("New password and confirm password do not match")
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), 6)
	if err != nil {
		return nil, gqlerror.Errorf("failed to generate hash password")
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := employeeColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("failed to change password")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("user not found")
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
