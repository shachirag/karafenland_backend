package drink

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

func GetAllDrinks(ctx context.Context, db *database.DB, search string) ([]*model.Drinks, error) {
	var (
		drinkColl = db.GetCollection("drink")
	)

	filter := bson.M{
		"isDeleted": false,
	}

	if search != "" {
		filter["name"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := drinkColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch drink")
	}
	defer cursor.Close(ctx)

	var drinkData []*model.Drinks
	for cursor.Next(ctx) {
		var drink entity.DrinkEntity
		if err := cursor.Decode(&drink); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde drinks")
		}

		drinkData = append(drinkData, &model.Drinks{
			ID:          drink.Id.Hex(),
			Name:        drink.Name,
			Price:       float64(drink.Price),
			Description: drink.Description,
			Photo:       drink.Image,
		})
	}

	if len(drinkData) == 0 {
		return []*model.Drinks{}, nil
	}

	return drinkData, nil

}
