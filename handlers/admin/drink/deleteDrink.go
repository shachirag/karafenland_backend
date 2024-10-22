package drink

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeleteDrink(ctx context.Context, db *database.DB, drinkId string) (*model.Response, error) {

	drinkObjID, err := primitive.ObjectIDFromHex(drinkId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid drink Id")
	}

	filter := bson.M{
		"_id": drinkObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	updateRes, err := db.GetCollection("drink").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete drink")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No drink found")
	}

	return &model.Response{
		Message: "Drink deleted Successfully",
	}, nil
}
