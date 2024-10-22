package drink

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

func GetDrink(ctx context.Context, db *database.DB, drinkId string) (*model.Drink, error) {
	var drink entity.DrinkEntity

	drinkObjID, err := primitive.ObjectIDFromHex(drinkId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid drink Id")
	}

	drinkColl := db.GetCollection("drink")

	err = drinkColl.FindOne(ctx, bson.M{"_id": drinkObjID}).Decode(&drink)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("drink not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch drink")
	}

	return &model.Drink{
		ID:          drink.Id.Hex(),
		Name:        drink.Name,
		Price:       float64(drink.Price),
		Description: drink.Description,
		Photo:       drink.Image,
	}, nil
}
