package bottle

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllBottles(ctx context.Context, db *database.DB, search string) ([]*model.Bottles, error) {
	var (
		bottleColl = db.GetCollection("bottle")
	)

	filter := bson.M{
		"isDeleted": false,
	}

	if search != "" {
		filter["name"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bottleColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch bottle")
	}
	defer cursor.Close(ctx)

	var bottleData []*model.Bottles
	for cursor.Next(ctx) {
		var bottle entity.BottleEntity
		if err := cursor.Decode(&bottle); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde bottles")
		}

		bottleData = append(bottleData, &model.Bottles{
			ID:       bottle.Id.Hex(),
			Name:     bottle.Name,
			Price:    float64(bottle.Price),
			Quantity: int(bottle.Quantity),
		})

	}

	if len(bottleData) == 0 {
		return []*model.Bottles{}, nil
	}

	return bottleData, nil

}
