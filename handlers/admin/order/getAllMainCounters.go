package order

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllCounters(ctx context.Context, db *database.DB, date string) ([]*model.AllCounters, error) {
	var (
		orderColl = db.GetCollection("order")
	)

	filter := bson.M{
		"status": "paid",
	}

	if date != "" {
		parsedDate, err := time.Parse("02/01/2006", date)
		if err != nil {
			return nil, gqlerror.Errorf("Invalid date format: %s. Expected format is DD/MM/YYYY", date)
		}

		startOfDay := parsedDate
		endOfDay := parsedDate.Add(24 * time.Hour)

		filter["updatedAt"] = bson.M{
			"$gte": startOfDay,
			"$lt":  endOfDay,
		}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := orderColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch order")
	}
	defer cursor.Close(ctx)

	var orderData []*model.AllCounters
	seenCounters := make(map[string]struct{})

	for cursor.Next(ctx) {
		var order entity.OrderEntity
		if err := cursor.Decode(&order); err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}

		counterKey := order.CounterDetails.CounterName

		if _, exists := seenCounters[counterKey]; !exists {
			orderData = append(orderData, &model.AllCounters{
				EmployeeID:    order.CounterDetails.EmployeeID.Hex(),
				EmployeeEmail: order.CounterDetails.EmployeeEmail,
				EmployeeName:  order.CounterDetails.EmployeeName,
				CounterName:   order.CounterDetails.CounterName,
			})
			seenCounters[counterKey] = struct{}{}
		}
	}

	if len(orderData) == 0 {
		return []*model.AllCounters{}, nil
	}

	return orderData, nil
}
