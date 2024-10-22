package employee

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllEmployees(ctx context.Context, db *database.DB, search string) ([]*model.Employees, error) {
	var (
		employeeColl = db.GetCollection("employee")
	)

	filter := bson.M{
		"isDeleted": false,
	}

	if search != "" {
		filter["firstName"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := employeeColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch employee")
	}
	defer cursor.Close(ctx)

	var employeeData []*model.Employees
	for cursor.Next(ctx) {
		var employee entity.EmployeeEntity
		if err := cursor.Decode(&employee); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde employees")
		}

		employeeData = append(employeeData, &model.Employees{
			ID:              employee.Id.Hex(),
			FirstName:       employee.FirstName,
			LastName:        employee.LastName,
			Email:           employee.Email,
			CounterAssigned: employee.CounterAssigned,
			Photo:           employee.Image,
		})
	}

	if len(employeeData) == 0 {
		return []*model.Employees{}, nil
	}

	return employeeData, nil

}
