package bottle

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

func GetBottle(ctx context.Context, db *database.DB, bottleId string) (*model.Bottle, error) {
	var bottle entity.BottleEntity

	bottleObjID, err := primitive.ObjectIDFromHex(bottleId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid bottle Id")
	}

	bottleColl := db.GetCollection("bottle")

	err = bottleColl.FindOne(ctx, bson.M{"_id": bottleObjID}).Decode(&bottle)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("bottle not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch bottle")
	}

	return &model.Bottle{
		ID:       bottle.Id.Hex(),
		Name:     bottle.Name,
		Price:    float64(bottle.Price),
		Quantity: int(bottle.Quantity),
	}, nil
}
