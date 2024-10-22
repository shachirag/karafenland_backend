package drink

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

func EditDrink(ctx context.Context, db *database.DB, drinkId string, input model.EditDrinkRequestInput) (*model.Response, error) {
	var drinkColl = db.GetCollection("drink")

	drinkObjID, err := primitive.ObjectIDFromHex(drinkId)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid drink Id")
	}

	var photoURL string
	if input.NewPhoto != nil {
		file := input.NewPhoto.File
		fileHeader := input.NewPhoto.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("drink/%v-pic%v", id.Hex(), fileExtension)

		photoURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		photoURL = input.OldPhoto
	}

	update := bson.M{
		"$set": bson.M{
			"name":        input.Name,
			"price":       float32(input.Price),
			"description": input.Description,
			"image":       photoURL,
			"updatedAt":   time.Now().UTC(),
		},
	}

	updateRes, err := drinkColl.UpdateOne(ctx, bson.M{"_id": drinkObjID}, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update drink")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No drink found")
	}

	return &model.Response{
		Message: "Drink Updated Successfully",
	}, nil
}
