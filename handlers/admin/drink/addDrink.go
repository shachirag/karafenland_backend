package drink

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"path/filepath"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddDrink(ctx context.Context, db *database.DB, data model.DrinkRequestInput) (*model.Response, error) {
	var (
		drinkColl = db.GetCollection("drink")
		drink     entity.DrinkEntity
	)

	var imageUrl string
	var err error
	if data.Photo != nil {
		imageFile := data.Photo.File
		fileHeader := data.Photo.Filename

		fileExtension := filepath.Ext(fileHeader)

		logoFileName := fmt.Sprintf("drink/%v%v", primitive.NewObjectID().Hex(), fileExtension)

		imageUrl, err = utils.UploadToS3(logoFileName, imageFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to uplaod Photo")
		}
	}

	id := primitive.NewObjectID()

	drink = entity.DrinkEntity{
		Id:          id,
		Name:        data.Name,
		Price:       float32(data.Price),
		Description: data.Description,
		Image:       imageUrl,
		IsDeleted:   false,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	_, err = drinkColl.InsertOne(ctx, drink)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert drink")
	}

	return &model.Response{
		Message: "Drink Saved Successfully",
	}, nil
}
