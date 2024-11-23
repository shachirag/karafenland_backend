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

func GetOrderSales(ctx context.Context, db *database.DB, interval string) (*model.OrderSalesForLineGraph, error) {
	var data []*model.OrderSalesForLineGraphData
	var err error

	var valueOfCurrentKey string

	now := time.Now().UTC()
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	switch interval {
	case "monthly":
		data, err = GetOrderSalesMonthly(ctx, db)
		if err == nil {
			valueOfCurrentKey = monthNames[now.Month()-1]
		}
	case "all":
		data, err = GetOrderSalesAll(ctx, db)
		if err == nil {
			valueOfCurrentKey = ""
		}
	case "yearly":
		data, err = GetOrderSalesYearly(ctx, db)
		if err == nil {
			valueOfCurrentKey = fmt.Sprintf("%d", now.Year())
		}
	default:
		return nil, fmt.Errorf("invalid interval: %s", interval)
	}

	if err != nil {
		return nil, err
	}

	return &model.OrderSalesForLineGraph{
		Current:                    &valueOfCurrentKey,
		OrderSalesForLineGraphData: data,
	}, nil
}

func GetOrderSalesYearly(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraphData, error) {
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

	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	var results []*model.OrderSalesForLineGraphData
	for i := 0; i < 12; i++ {
		results = append(results, &model.OrderSalesForLineGraphData{
			Date:              monthNames[i],
			TotalBottlesSales: nil,
			TotalDrinksSales:  nil,
		})
	}

	for cursor.Next(ctx) {
		var result struct {
			ID                bson.M  `bson:"_id"`
			TotalBottlesSales float64 `bson:"totalBottlesSales"`
			TotalDrinksSales  float64 `bson:"totalDrinksSales"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		monthIndex := result.ID["month"].(int32) - 1
		results[monthIndex].TotalBottlesSales = new(float64)
		*results[monthIndex].TotalBottlesSales = result.TotalBottlesSales

		results[monthIndex].TotalDrinksSales = new(float64)
		*results[monthIndex].TotalDrinksSales = result.TotalDrinksSales
	}

	currentMonthIndex := int(now.Month()) - 1
	for i := 0; i <= currentMonthIndex; i++ {
		if results[i].TotalBottlesSales == nil {
			results[i].TotalBottlesSales = new(float64)
			*results[i].TotalBottlesSales = 0
		}
		if results[i].TotalDrinksSales == nil {
			results[i].TotalDrinksSales = new(float64)
			*results[i].TotalDrinksSales = 0
		}
	}

	for i := currentMonthIndex + 1; i < 12; i++ {
		results[i].TotalBottlesSales = nil
		results[i].TotalDrinksSales = nil
	}

	return results, cursor.Err()
}

func GetOrderSalesAll(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraphData, error) {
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

	var results []*model.OrderSalesForLineGraphData
	for i := startYear; i <= endYear; i++ {
		results = append(results, &model.OrderSalesForLineGraphData{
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
		if i < currentYear-startYear {
			if results[i].TotalBottlesSales == nil {
				results[i].TotalBottlesSales = new(float64)
				*results[i].TotalBottlesSales = 0
			}
			if results[i].TotalDrinksSales == nil {
				results[i].TotalDrinksSales = new(float64)
				*results[i].TotalDrinksSales = 0
			}
		} else if i == currentYear-startYear { 
			if results[i].TotalBottlesSales == nil {
				results[i].TotalBottlesSales = new(float64)
				*results[i].TotalBottlesSales = 0
			}
			if results[i].TotalDrinksSales == nil {
				results[i].TotalDrinksSales = new(float64)
				*results[i].TotalDrinksSales = 0
			}
		} else { 
			results[i].TotalBottlesSales = nil
			results[i].TotalDrinksSales = nil
		}
	}

	return results, cursor.Err()
}

func GetOrderSalesMonthly(ctx context.Context, db *database.DB) ([]*model.OrderSalesForLineGraphData, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()
	currentYear := now.Year()
	currentMonth := now.Month()
	currentDay := now.Day()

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

	totalDaysInMonth := time.Date(currentYear, currentMonth+1, 0, 0, 0, 0, 0, now.Location()).Day()
	results := make([]*model.OrderSalesForLineGraphData, totalDaysInMonth)
	for i := 1; i <= totalDaysInMonth; i++ {
		results[i-1] = &model.OrderSalesForLineGraphData{
			Date:              fmt.Sprintf("%d", i),
			TotalBottlesSales: new(float64),
			TotalDrinksSales:  new(float64),
		}

		if i < currentDay {
			*results[i-1].TotalBottlesSales = 0
			*results[i-1].TotalDrinksSales = 0
		} else if i == currentDay {
			*results[i-1].TotalBottlesSales = 0
			*results[i-1].TotalDrinksSales = 0
		} else {
			results[i-1] = &model.OrderSalesForLineGraphData{
				Date:              fmt.Sprintf("%d", i),
				TotalBottlesSales: nil,
				TotalDrinksSales:  nil,
			}
		}
	}

	for cursor.Next(ctx) {
		var result struct {
			ID struct {
				Day int32 `bson:"day"`
			} `bson:"_id"`
			TotalBottlesSales float64 `bson:"totalBottlesSales"`
			TotalDrinksSales  float64 `bson:"totalDrinksSales"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		dayIndex := int(result.ID.Day) - 1
		*results[dayIndex].TotalBottlesSales = result.TotalBottlesSales
		*results[dayIndex].TotalDrinksSales = result.TotalDrinksSales
	}

	return results, cursor.Err()
}
