package bottle

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func EditBottle(ctx context.Context, db *database.DB, bottleId string, input model.EditBottleRequestInput) (*model.Response, error) {
	var bottleColl = db.GetCollection("bottle")

	bottleObjID, err := primitive.ObjectIDFromHex(bottleId)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid bottle Id")
	}

	update := bson.M{
		"$set": bson.M{
			"name":      input.Name,
			"price":     float32(input.Price),
			"quantity":  int32(input.Quantity),
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := bottleColl.UpdateOne(ctx, bson.M{"_id": bottleObjID}, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update bottle")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No bottle found")
	}

	return &model.Response{
		Message: "Bottle Updated Successfully",
	}, nil
}
