package bottle

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeleteBottle(ctx context.Context, db *database.DB, bottleId string) (*model.Response, error) {

	bottleObjID, err := primitive.ObjectIDFromHex(bottleId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid bottle Id")
	}

	filter := bson.M{
		"_id": bottleObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	updateRes, err := db.GetCollection("bottle").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete bottle")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No bottle found")
	}

	return &model.Response{
		Message: "Bottle deleted Successfully",
	}, nil
}
