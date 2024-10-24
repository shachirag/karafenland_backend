package order

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetOrdersByCounter(ctx context.Context, db *database.DB, counterName string, date string) (*model.OrdersByCounter, error) {
	var (
		orderColl = db.GetCollection("order")
	)

	employeeData, err := utils.ExtractEmployeeFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"counterDetails.counterName": counterName,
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

	var totalBottles, totalDrinks int32
	var orderData []*model.Orders

	for cursor.Next(ctx) {
		var order entity.OrderEntity
		if err := cursor.Decode(&order); err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}

		for _, item := range order.Items {
			if item.Type == "bottle" {
				totalBottles += item.Quantity
			} else if item.Type == "drink" {
				totalDrinks += item.Quantity
			}
		}

		var itemsCount int
		if len(order.Items) > 0 {
			itemsCount = len(order.Items)
		}

		orderData = append(orderData, &model.Orders{
			OrderID:       order.OrderID,
			CreatedAt:     order.CreatedAt.Format(time.RFC3339),
			NumberOfItems: itemsCount,
			OrderPrice:    order.OrderPrice.TotalPrice,
			Status:        order.Status,
		})
	}

	var counterAssigned string
	if employeeData.CounterAssigned != nil {
		counterAssigned = *employeeData.CounterAssigned
	}

	if len(orderData) == 0 {
		return &model.OrdersByCounter{
			TotalRevenue: employeeData.TotalEarnings,
			TotalBottles: int(totalBottles),
			TotalDrinks:  int(totalDrinks),
			CounterName:  counterAssigned,
			EmployeeID:   employeeData.Id.Hex(),
			EmployeeName: employeeData.FirstName + " " + employeeData.LastName,
			Orders:       []*model.Orders{},
		}, nil
	}

	return &model.OrdersByCounter{
		TotalRevenue: employeeData.TotalEarnings,
		TotalBottles: int(totalBottles),
		TotalDrinks:  int(totalDrinks),
		CounterName:  counterAssigned,
		EmployeeID:   employeeData.Id.Hex(),
		EmployeeName: employeeData.FirstName + " " + employeeData.LastName,
		Orders:       orderData,
	}, nil
}
