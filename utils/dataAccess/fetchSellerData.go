package dataAccess

import (
	"context"
	"karafenland_backend/entity"
	"karafenland_backend/database"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchEmployeeDetails(ctx context.Context, db *database.DB,employeeIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.EmployeeEntity, error) {
	employeeDetails := make(map[primitive.ObjectID]entity.EmployeeEntity)
	if len(employeeIDs) > 0 {
		employeeFilter := bson.M{"_id": bson.M{"$in": employeeIDs}}
		employeeCur, err := db.GetCollection("employee").Find(ctx, employeeFilter)
		if err != nil {
			return nil, err
		}
		defer employeeCur.Close(ctx)

		for employeeCur.Next(ctx) {
			var employee entity.EmployeeEntity
			err := employeeCur.Decode(&employee)
			if err != nil {
				return nil, err
			}
			employeeDetails[employee.Id] = employee
		}
	}
	return employeeDetails, nil
}
