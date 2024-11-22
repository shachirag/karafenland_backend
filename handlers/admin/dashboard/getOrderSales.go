package dashboard

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/graph/model"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetOrderSales(ctx context.Context, db *database.DB, interval string) ([]*model.OrderSalesForLineGraph, error) {
	switch interval {
	case "monthly":
		return GetOrderSalesMonthly(ctx, db)
	case "all":
		return GetOrderSalesAll(ctx, db)
	case "yearly":
		return GetOrderSalesYearly(ctx, db)
	default:
		return nil, fmt.Errorf("invalid interval: %s", interval)
	}
}

func GetOrderSalesAll(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraph, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()
	currentYear := now.Year()

	startYear := currentYear - 7
	endYear := currentYear + 2

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{
			{Key: "createdAt", Value: bson.D{
				{Key: "$gte", Value: time.Date(startYear, 1, 1, 0, 0, 0, 0, now.Location())},
				{Key: "$lt", Value: time.Date(endYear+1, 1, 1, 0, 0, 0, 0, now.Location())},
			}},
		}},
	}

	unwindStage := bson.D{
		{Key: "$unwind", Value: "$items"},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
			}},
			{Key: "totalBottlesSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "bottle"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
			{Key: "totalDrinksSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "drink"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.year", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, unwindStage, groupStage, sortStage}
	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*model.OrderSalesForLineGraph

	for i := startYear; i <= endYear; i++ {
		results = append(results, &model.OrderSalesForLineGraph{
			Date:              strconv.Itoa(i),
			TotalBottlesSales: nil,
			TotalDrinksSales:  nil,
		})
	}

	for cursor.Next(ctx) {
		var result struct {
			ID                bson.M  `bson:"_id"`
			TotalBottlesSales float32 `bson:"totalBottlesSales"`
			TotalDrinksSales  float32 `bson:"totalDrinksSales"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		year := result.ID["year"].(int32)

		yearIndex := int(year) - startYear

		results[yearIndex].TotalBottlesSales = new(float64)
		*results[yearIndex].TotalBottlesSales = float64(result.TotalBottlesSales)

		results[yearIndex].TotalDrinksSales = new(float64)
		*results[yearIndex].TotalDrinksSales = float64(result.TotalDrinksSales)
	}

	for i := 0; i < len(results); i++ {
		if results[i].TotalBottlesSales == nil {
			if i < len(results)-1 {
				results[i].TotalBottlesSales = new(float64)
				*results[i].TotalBottlesSales = 0
			}
		}

		if results[i].TotalDrinksSales == nil {
			if i < len(results)-1 {
				results[i].TotalDrinksSales = new(float64)
				*results[i].TotalDrinksSales = 0
			}
		}
	}

	return results, cursor.Err()
}

func GetOrderSalesMonthly(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraph, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()
	currentYear := now.Year()
	currentMonth := now.Month()

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{
			{Key: "createdAt", Value: bson.D{
				{Key: "$gte", Value: time.Date(currentYear, currentMonth, 1, 0, 0, 0, 0, now.Location())},
				{Key: "$lt", Value: time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, now.Location())},
			}},
		}},
	}

	unwindStage := bson.D{
		{Key: "$unwind", Value: "$items"},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "day", Value: bson.D{{Key: "$dayOfMonth", Value: "$createdAt"}}},
			}},
			{Key: "totalBottlesSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "bottle"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
			{Key: "totalDrinksSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "drink"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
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
	for i := 1; i <= int(now.Day()); i++ {
		date := time.Date(currentYear, currentMonth, i, 0, 0, 0, 0, now.Location()).Format("2 Jan")
		results = append(results, &model.OrderSalesForLineGraph{
			Date:              date,
			TotalBottlesSales: nil,
			TotalDrinksSales:  nil,
		})
	}

	for cursor.Next(ctx) {
		var result struct {
			ID                bson.M  `bson:"_id"`
			TotalBottlesSales float32 `bson:"totalBottlesSales"`
			TotalDrinksSales  float32 `bson:"totalDrinksSales"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		dayIndex := int(result.ID["day"].(int32)) - 1
		results[dayIndex].TotalBottlesSales = new(float64)
		*results[dayIndex].TotalBottlesSales = float64(result.TotalBottlesSales)

		results[dayIndex].TotalDrinksSales = new(float64)
		*results[dayIndex].TotalDrinksSales = float64(result.TotalDrinksSales)
	}

	for i := 0; i < int(now.Day()); i++ {
		if results[i].TotalBottlesSales == nil {
			results[i].TotalBottlesSales = new(float64)
			*results[i].TotalBottlesSales = 0
		}
		if results[i].TotalDrinksSales == nil {
			results[i].TotalDrinksSales = new(float64)
			*results[i].TotalDrinksSales = 0
		}
	}

	for i := int(now.Day()); i < len(results); i++ {
		results[i].TotalBottlesSales = nil
		results[i].TotalDrinksSales = nil
	}

	return results, cursor.Err()
}

func GetOrderSalesYearly(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraph, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()
	currentYear := now.Year()

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{
			{Key: "createdAt", Value: bson.D{
				{Key: "$gte", Value: time.Date(currentYear, 1, 1, 0, 0, 0, 0, now.Location())},
				{Key: "$lt", Value: time.Date(currentYear+1, 1, 1, 0, 0, 0, 0, now.Location())},
			}},
		}},
	}

	unwindStage := bson.D{
		{Key: "$unwind", Value: "$items"},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "month", Value: bson.D{{Key: "$month", Value: "$createdAt"}}},
			}},
			{Key: "totalBottlesSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "bottle"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
			{Key: "totalDrinksSales", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$items.type", "drink"}}},
						"$items.itemPrice.totalPrice",
						0,
					}},
				}},
			}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.month", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, unwindStage, groupStage, sortStage}
	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*model.OrderSalesForLineGraph
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	for i := 0; i < 12; i++ {
		results = append(results, &model.OrderSalesForLineGraph{
			Date:              monthNames[i],
			TotalBottlesSales: nil,
			TotalDrinksSales:  nil,
		})
	}

	for cursor.Next(ctx) {
		var result struct {
			ID                bson.M  `bson:"_id"`
			TotalBottlesSales float32 `bson:"totalBottlesSales"`
			TotalDrinksSales  float32 `bson:"totalDrinksSales"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		monthIndex := result.ID["month"].(int32) - 1

		results[monthIndex].TotalBottlesSales = new(float64)
		*results[monthIndex].TotalBottlesSales = float64(result.TotalBottlesSales)

		results[monthIndex].TotalDrinksSales = new(float64)
		*results[monthIndex].TotalDrinksSales = float64(result.TotalDrinksSales)
	}

	for i := 0; i < int(now.Month())-1; i++ {
		if results[i].TotalBottlesSales == nil {
			results[i].TotalBottlesSales = new(float64)
			*results[i].TotalBottlesSales = 0
		}
		if results[i].TotalDrinksSales == nil {
			results[i].TotalDrinksSales = new(float64)
			*results[i].TotalDrinksSales = 0
		}
	}

	currentMonthIndex := int(now.Month()) - 1
	if results[currentMonthIndex].TotalBottlesSales == nil {
		results[currentMonthIndex].TotalBottlesSales = new(float64)
		*results[currentMonthIndex].TotalBottlesSales = 0
	}
	if results[currentMonthIndex].TotalDrinksSales == nil {
		results[currentMonthIndex].TotalDrinksSales = new(float64)
		*results[currentMonthIndex].TotalDrinksSales = 0
	}

	for i := currentMonthIndex + 1; i < 12; i++ {
		results[i].TotalBottlesSales = nil
		results[i].TotalDrinksSales = nil
	}

	return results, cursor.Err()
}
