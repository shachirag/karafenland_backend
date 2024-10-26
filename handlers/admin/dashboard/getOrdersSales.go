package dashboard

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetOrderSales(ctx context.Context, db *database.DB, interval string) ([]*model.OrderSalesForLineGraph, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()

	var matchStage bson.D
	switch interval {
	case "weekly":
		startOfWeek := now.AddDate(0, 0, -6)
		endOfWeek := now.AddDate(0, 0, 1)
		matchStage = bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "createdAt", Value: bson.D{
					{Key: "$gte", Value: startOfWeek},
					{Key: "$lt", Value: endOfWeek},
				}},
			}},
		}
	case "monthly":
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		endOfMonth := startOfMonth.AddDate(0, 1, 0)
		matchStage = bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "createdAt", Value: bson.D{
					{Key: "$gte", Value: startOfMonth},
					{Key: "$lt", Value: endOfMonth},
				}},
			}},
		}
	case "yearly":
		startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		endOfYear := startOfYear.AddDate(1, 0, 0)
		matchStage = bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "createdAt", Value: bson.D{
					{Key: "$gte", Value: startOfYear},
					{Key: "$lt", Value: endOfYear},
				}},
			}},
		}
	}

	// Add `$unwind` stage to handle items array in each order
	unwindStage := bson.D{
		{Key: "$unwind", Value: "$items"},
	}

	var groupStage bson.D
	switch interval {
	case "weekly", "monthly":
		groupStage = bson.D{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: bson.D{
					{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
					{Key: "month", Value: bson.D{{Key: "$month", Value: "$createdAt"}}},
					{Key: "day", Value: bson.D{{Key: "$dayOfMonth", Value: "$createdAt"}}},
				}},
				{Key: "totalBottlesSales", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
					bson.D{{Key: "$eq", Value: bson.A{"$items.type", "bottle"}}},
					"$items.itemPrice.totalPrice",
					0,
				}}}}}},
				{Key: "totalDrinksSales", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
					bson.D{{Key: "$eq", Value: bson.A{"$items.type", "drink"}}},
					"$items.itemPrice.totalPrice",
					0,
				}}}}}},
			}},
		}
	case "yearly":
		groupStage = bson.D{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: bson.D{
					{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
					{Key: "month", Value: bson.D{{Key: "$month", Value: "$createdAt"}}},
				}},
				{Key: "totalBottlesSales", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
					bson.D{{Key: "$eq", Value: bson.A{"$items.type", "bottle"}}},
					"$items.itemPrice.totalPrice",
					0,
				}}}}}},
				{Key: "totalDrinksSales", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
					bson.D{{Key: "$eq", Value: bson.A{"$items.type", "drink"}}},
					"$items.itemPrice.totalPrice",
					0,
				}}}}}},
			}},
		}
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.year", Value: 1},
			{Key: "_id.month", Value: 1},
			{Key: "_id.day", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, unwindStage, groupStage, sortStage}

	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*model.OrderSalesForLineGraph
	for cursor.Next(ctx) {
		var result struct {
			ID                bson.M  `bson:"_id"`
			TotalBottlesSales float32 `bson:"totalBottlesSales"`
			TotalDrinksSales  float32 `bson:"totalDrinksSales"`
		}
		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		var date string
		switch interval {
		case "weekly", "monthly":
			day := result.ID["day"].(int32)
			month := result.ID["month"].(int32)
			year := result.ID["year"].(int32)
			date = fmt.Sprintf("%02d-%02d-%d", day, month, year)
		case "yearly":
			month := time.Month(result.ID["month"].(int32))
			date = month.String()
		}

		results = append(results, &model.OrderSalesForLineGraph{
			Date:              date,
			TotalBottlesSales: float64(result.TotalBottlesSales),
			TotalDrinksSales:  float64(result.TotalDrinksSales),
		})
	}

	return results, cursor.Err()
}
