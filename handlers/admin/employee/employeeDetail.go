package employee

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetEmployee(ctx context.Context, db *database.DB, employeeId string) (*model.Employee, error) {
	var employee entity.EmployeeEntity

	employeeObjID, err := primitive.ObjectIDFromHex(employeeId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid employee Id")
	}

	employeeColl := db.GetCollection("employee")

	err = employeeColl.FindOne(ctx, bson.M{"_id": employeeObjID}).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("employee not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch employee")
	}

	return &model.Employee{
		ID:              employee.Id.Hex(),
		FirstName:       employee.FirstName,
		LastName:        employee.LastName,
		Email:           employee.Email,
		CounterAssigned: employee.CounterAssigned,
		Photo:           employee.Image,
	}, nil
}
