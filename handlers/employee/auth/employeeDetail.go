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

func Employee(ctx context.Context, db *database.DB) (*model.EmployeeLoginResponse, error) {

	var employee entity.EmployeeEntity

	employeeData, err := utils.ExtractEmployeeFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to get employee")
	}

	filter := bson.M{
		"_id": employeeData.Id,
	}

	err = db.GetCollection("employee").FindOne(ctx, filter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("no employee found")
		}
		return nil, gqlerror.Errorf("Failed to get employee")
	}

	return &model.EmployeeLoginResponse{
		ID:              employee.Id.Hex(),
		FirstName:       employee.FirstName,
		LastName:        employee.LastName,
		Email:           employee.Email,
		Photo:           employee.Image,
		CounterAssigned: employee.CounterAssigned,
		Token:           "",
		Role:            "employee",
	}, nil

}
