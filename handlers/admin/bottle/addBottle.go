package bottle

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddBottle(ctx context.Context, db *database.DB, data model.BottleRequestInput) (*model.Response, error) {
	var (
		bottleColl = db.GetCollection("bottle")
		bottle     entity.BottleEntity
	)

	id := primitive.NewObjectID()

	bottle = entity.BottleEntity{
		Id:        id,
		Name:      data.Name,
		Price:     float32(data.Price),
		Quantity:  int32(data.Quantity),
		IsDeleted: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err := bottleColl.InsertOne(ctx, bottle)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert bottle")
	}

	return &model.Response{
		Message: "Bottle Saved Successfully",
	}, nil
}
