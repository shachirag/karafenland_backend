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

func AdminEditProfile(ctx context.Context, db *database.DB, input model.EditAdminProfileSignupInput) (*model.Response, error) {

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("no admin found")
	}

	filter := bson.M{
		"_id": adminData.Id,
	}

	var photoUrl string
	if input.NewPhoto != nil {
		file := input.NewPhoto.File
		fileHeader := input.NewPhoto.Filename
		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("admin/%v-%v", id.Hex(), fileExtension)
		photoUrl, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload photo")
		}
	} else {
		photoUrl = input.OldPhoto
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": input.FistName,
			"lastName":  input.LastName,
			"image":     photoUrl,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := db.GetCollection("admin").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("failed to update admin")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("no admin found")
	}

	return &model.Response{
		Message: "Profile Updated Succesfully",
	}, nil

}
