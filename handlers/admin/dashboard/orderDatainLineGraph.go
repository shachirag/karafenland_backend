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

func GetOrderData(ctx context.Context, db *database.DB, interval string) ([]*model.OrderDataForLineGraph, error) {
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
				{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
			}},
		}

	case "yearly":
		groupStage = bson.D{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: bson.D{
					{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
					{Key: "month", Value: bson.D{{Key: "$month", Value: "$createdAt"}}},
				}},
				{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
			}},
		}

	case "all":
		groupStage = bson.D{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: bson.D{
					{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
				}},
				{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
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

	var pipeline mongo.Pipeline
	if interval != "all" {
		pipeline = append(pipeline, matchStage)
	}
	pipeline = append(pipeline, groupStage, sortStage)

	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*model.OrderDataForLineGraph
	for cursor.Next(ctx) {
		var result struct {
			ID          bson.M `bson:"_id"`
			TotalOrders int    `bson:"totalOrders"`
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

		case "all":
			year := result.ID["year"].(int32)
			date = fmt.Sprintf("%d", year)
		}

		results = append(results, &model.OrderDataForLineGraph{
			Date:        date,
			TotalOrders: result.TotalOrders,
		})
	}

	return results, cursor.Err()
}
