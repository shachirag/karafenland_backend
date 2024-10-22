package home

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func BottlesAndDrinks(ctx context.Context, db *database.DB) (*model.BottlesAndDrinks, error) {
	var (
		drinkColl  = db.GetCollection("drink")
		bottleColl = db.GetCollection("bottle")
	)

	filter := bson.M{
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	drinkCursor, err := drinkColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch drinks")
	}
	defer drinkCursor.Close(ctx)

	var drinkData []*model.DrinksListing
	for drinkCursor.Next(ctx) {
		var drink entity.DrinkEntity
		if err := drinkCursor.Decode(&drink); err != nil {
			return nil, gqlerror.Errorf("Failed to decode drinks")
		}

		drinkData = append(drinkData, &model.DrinksListing{
			ID:          drink.Id.Hex(),
			Name:        drink.Name,
			Price:       float64(drink.Price),
			Description: drink.Description,
			Photo:       drink.Image,
		})
	}

	if drinkData == nil {
		drinkData = []*model.DrinksListing{}
	}

	bottleCursor, err := bottleColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch bottles")
	}
	defer bottleCursor.Close(ctx)

	var bottleData []*model.BottlesListing
	for bottleCursor.Next(ctx) {
		var bottle entity.BottleEntity
		if err := bottleCursor.Decode(&bottle); err != nil {
			return nil, gqlerror.Errorf("Failed to decode bottles")
		}

		bottleData = append(bottleData, &model.BottlesListing{
			ID:       bottle.Id.Hex(),
			Name:     bottle.Name,
			Price:    float64(bottle.Price),
			Quantity: int(bottle.Quantity),
		})
	}

	if bottleData == nil {
		bottleData = []*model.BottlesListing{}
	}

	return &model.BottlesAndDrinks{
		Bottles: bottleData,
		Drinks:  drinkData,
	}, nil
}
