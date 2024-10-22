package employee

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"path/filepath"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func EditEmployee(ctx context.Context, db *database.DB, employeeId string, input model.EditEmployeeRequestInput) (*model.Response, error) {
	var employeeColl = db.GetCollection("employee")

	employeeObjID, err := primitive.ObjectIDFromHex(employeeId)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid employee Id")
	}

	var photoURL string
	if input.NewPhoto != nil {
		file := input.NewPhoto.File
		fileHeader := input.NewPhoto.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("employee/%v-pic%v", id.Hex(), fileExtension)

		photoURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		photoURL = input.OldPhoto
	}

	update := bson.M{
		"$set": bson.M{
			"firstName":       input.FirstName,
			"lastName":        input.LastName,
			"counterAssigned": input.CounterAssigned,
			"image":           photoURL,
			"updatedAt":       time.Now().UTC(),
		},
	}

	updateRes, err := employeeColl.UpdateOne(ctx, bson.M{"_id": employeeObjID}, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update employee")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No employee found")
	}

	return &model.Response{
		Message: "Employee Updated Successfully",
	}, nil
}
