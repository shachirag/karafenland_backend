package employee

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeleteEmployee(ctx context.Context, db *database.DB, employeeId string) (*model.Response, error) {

	employeeObjID, err := primitive.ObjectIDFromHex(employeeId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid employee Id")
	}

	filter := bson.M{
		"_id": employeeObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	updateRes, err := db.GetCollection("employee").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete employee")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No employee found")
	}

	return &model.Response{
		Message: "Employee deleted Successfully",
	}, nil
}
