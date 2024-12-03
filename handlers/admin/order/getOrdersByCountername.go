package order

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetOrdersByCounter(ctx context.Context, db *database.DB, employeeId string, date string) (*model.OrdersByCounter, error) {
	var (
		orderColl           = db.GetCollection("order")
		dateWiseEarningColl = db.GetCollection("dateWiseEarning")
	)

	employeeObjId, err := primitive.ObjectIDFromHex(employeeId)
	if err != nil {
		return nil, gqlerror.Errorf("Ifailed to convert objectId")
	}

	employeeFilter := bson.M{
		"_id": employeeObjId,
	}

	var employee entity.EmployeeEntity
	employeeColl := db.GetCollection("employee")
	err = employeeColl.FindOne(ctx, employeeFilter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("employee not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch employee")
	}

	var dateWiseEarning entity.DateWiseEarningsEntity
	var earnings float64
	if date != "" {
		parsedDate, err := time.Parse("02/01/2006", date)
		if err != nil {
			return nil, gqlerror.Errorf("Invalid date format: %s. Expected format is DD/MM/YYYY", date)
		}

		startOfDay := parsedDate.UTC().Truncate(24 * time.Hour)
		endOfDay := startOfDay.Add(24 * time.Hour)

		dateFilter := bson.M{
			"date": bson.M{
				"$gte": startOfDay,
				"$lt":  endOfDay,
			},
			"employeeId": employeeObjId,
		}
		err = dateWiseEarningColl.FindOne(ctx, dateFilter).Decode(&dateWiseEarning)
		if err == nil {
			earnings = dateWiseEarning.Earnings
			fmt.Println(earnings)
		} else if err != mongo.ErrNoDocuments {
			fmt.Println("61", earnings)
			return nil, gqlerror.Errorf("Failed to fetch earnings from dateWiseEarning collection" + err.Error())
		}
	}

	filter := bson.M{
		"counterDetails.employeeId": employeeObjId,
	}

	if date != "" {
		parsedDate, err := time.Parse("02/01/2006", date)
		if err != nil {
			return nil, gqlerror.Errorf("Invalid date format: %s. Expected format is DD/MM/YYYY", date)
		}

		startOfDay := parsedDate
		endOfDay := parsedDate.Add(24 * time.Hour)

		filter["createdAt"] = bson.M{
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
				totalBottles = totalBottles + 1
			} else if item.Type == "drink" {
				totalDrinks = totalDrinks + 1
			}
		}

		var itemsCount int
		if len(order.Items) > 0 {
			itemsCount = len(order.Items)
		}

		var items []*model.Items
		for _, item := range order.Items {
			convertedItems := &model.Items{
				Quantity:  int(item.Quantity),
				ItemPrice: item.ItemPrice.TotalPrice,
			}

			if item.BottleDetails != nil {
				convertedItems.BottleDetails = &model.BottleDetails{
					BottleID: item.BottleDetails.ID.Hex(),
					Name:     item.BottleDetails.Name,
				}
			}

			if item.DrinkDetails != nil {
				convertedItems.DrinkDetails = &model.DrinkDetails{
					DrinkID: item.DrinkDetails.ID.Hex(),
					Name:    item.DrinkDetails.Name,
				}
			}
			items = append(items, convertedItems)
		}

		orderData = append(orderData, &model.Orders{
			ID:            order.ID.Hex(),
			OrderID:       order.OrderID,
			CreatedAt:     order.CreatedAt.Format(time.RFC3339),
			NumberOfItems: itemsCount,
			Items:         items,
			OrderPrice:    order.OrderPrice.TotalPrice,
			Status:        order.Status,
		})
	}

	var counterAssigned string
	if employee.CounterAssigned != nil {
		counterAssigned = *employee.CounterAssigned
	}

	if len(orderData) == 0 {
		return &model.OrdersByCounter{
			TotalRevenue: earnings,
			TotalBottles: int(totalBottles),
			TotalDrinks:  int(totalDrinks),
			CounterName:  counterAssigned,
			EmployeeID:   employee.Id.Hex(),
			EmployeeName: employee.FirstName + " " + employee.LastName,
			Orders:       []*model.Orders{},
		}, nil
	}

	return &model.OrdersByCounter{
		TotalRevenue: earnings,
		TotalBottles: int(totalBottles),
		TotalDrinks:  int(totalDrinks),
		CounterName:  counterAssigned,
		EmployeeID:   employee.Id.Hex(),
		EmployeeName: employee.FirstName + " " + employee.LastName,
		Orders:       orderData,
	}, nil
}
