package auth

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

func EmployeeEditProfile(ctx context.Context, db *database.DB, input model.EditEmployeeProfileSignupInput) (*model.Response, error) {

	employeeData, err := utils.ExtractEmployeeFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("no employee found")
	}

	filter := bson.M{
		"_id": employeeData.Id,
	}

	var photoUrl string
	if input.NewCurrentPhoto != nil {
		file := input.NewCurrentPhoto.File
		fileHeader := input.NewCurrentPhoto.Filename
		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("employee/%v-%v", id.Hex(), fileExtension)
		photoUrl, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload photo")
		}
	} else {
		photoUrl = input.OldCurrentPhoto
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": input.FistName,
			"lastName":  input.LastName,
			"image":     photoUrl,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := db.GetCollection("employee").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("failed to update employee")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("no employee found")
	}

	return &model.Response{
		Message: "Profile Updated Succesfully",
	}, nil

}
