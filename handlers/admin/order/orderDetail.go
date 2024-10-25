package order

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

func GetOrderDetail(ctx context.Context, db *database.DB, id string) (*model.OrderDetail, error) {
	var order entity.OrderEntity

	orderObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("invalid order Id")
	}

	orderColl := db.GetCollection("order")

	err = orderColl.FindOne(ctx, bson.M{"_id": orderObjID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("order not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch order")
	}

	var items []*model.Items
	for _, order := range order.Items {
		convertedItems := &model.Items{
			Quantity:  int(order.Quantity),
			ItemPrice: order.ItemPrice.TotalPrice,
		}

		if order.BottleDetails != nil {
			convertedItems.BottleDetails = &model.BottleDetails{
				BottleID: order.BottleDetails.ID.Hex(),
				Name:     order.BottleDetails.Name,
			}
		}

		if order.DrinkDetails != nil {
			convertedItems.DrinkDetails = &model.DrinkDetails{
				DrinkID: order.DrinkDetails.ID.Hex(),
				Name:    order.DrinkDetails.Name,
			}
		}
		items = append(items, convertedItems)
	}

	return &model.OrderDetail{
		ID:         order.ID.Hex(),
		OrderID:    order.OrderID,
		OrderPrice: order.OrderPrice.TotalPrice,
		Status:     order.Status,
		Items:      items,
	}, nil
}
