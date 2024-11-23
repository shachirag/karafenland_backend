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

func GetOrderData(ctx context.Context, db *database.DB, interval string) (*model.OrderDataForLineGraph, error) {
	var data []*model.OrderDataForLineGraphData
	var err error

	var valueOfCurrentKey string

	now := time.Now().UTC()
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	switch interval {
	case "monthly":
		data, err = GetOrderDataMonthly(ctx, db)
		if err == nil {
			valueOfCurrentKey = monthNames[now.Month()-1]
		}
	case "all":
		data, err = GetOrderDataAll(ctx, db)
		if err == nil {
			valueOfCurrentKey = ""
		}
	case "yearly":
		data, err = GetOrderDataYearly(ctx, db)
		if err == nil {
			valueOfCurrentKey = fmt.Sprintf("%d", now.Year())
		}
	default:
		return nil, fmt.Errorf("invalid interval: %s", interval)
	}

	if err != nil {
		return nil, err
	}

	return &model.OrderDataForLineGraph{
		Current:                   &valueOfCurrentKey,
		OrderDataForLineGraphData: data,
	}, nil
}

func GetOrderDataAll(ctx context.Context, db *database.DB) ([]*model.OrderDataForLineGraphData, error) {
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
			}}}},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "year", Value: bson.D{{Key: "$year", Value: "$createdAt"}}},
			}},
			{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.year", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, groupStage, sortStage}

	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	results := make(map[int]int)
	for cursor.Next(ctx) {
		var result struct {
			ID          struct{ Year int } `bson:"_id"`
			TotalOrders int                `bson:"totalOrders"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		results[result.ID.Year] = result.TotalOrders
	}

	var finalResults []*model.OrderDataForLineGraphData
	for year := startYear; year <= endYear; year++ {
		var totalOrdersPtr *int

		if year == currentYear || year < currentYear {
			if total, exists := results[year]; exists {
				totalOrdersPtr = new(int)
				*totalOrdersPtr = total
			} else {
				zero := 0
				totalOrdersPtr = &zero
			}
		} else if year > currentYear {
			totalOrdersPtr = nil
		}

		finalResults = append(finalResults, &model.OrderDataForLineGraphData{
			Date:        fmt.Sprintf("%d", year),
			TotalOrders: totalOrdersPtr,
		})
	}

	return finalResults, cursor.Err()
}


func GetOrderDataYearly(ctx context.Context, db *database.DB) ([]*model.OrderDataForLineGraphData, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()

	startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	endOfYear := startOfYear.AddDate(1, 0, 0)

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{
			{Key: "createdAt", Value: bson.D{
				{Key: "$gte", Value: startOfYear},
				{Key: "$lt", Value: endOfYear},
			}},
		}},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "month", Value: bson.D{{Key: "$month", Value: "$createdAt"}}},
			}},
			{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.month", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, groupStage, sortStage}

	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	results := make(map[int]int)
	for cursor.Next(ctx) {
		var result struct {
			ID          struct{ Month int } `bson:"_id"`
			TotalOrders int                 `bson:"totalOrders"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		results[result.ID.Month] = result.TotalOrders
	}

	finalResults := make([]*model.OrderDataForLineGraphData, 0)
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	currentMonth := int(now.Month())

	for i := 1; i <= 12; i++ {
		monthName := months[i-1]
		totalOrders := results[i]
		var totalOrdersPtr *int

		if i <= currentMonth {
			if totalOrders == 0 {
				zero := 0
				totalOrdersPtr = &zero
			} else {
				totalOrdersPtr = &totalOrders
			}
		} else {
			totalOrdersPtr = nil
		}

		finalResults = append(finalResults, &model.OrderDataForLineGraphData{
			Date:        monthName,
			TotalOrders: totalOrdersPtr,
		})
	}

	return finalResults, cursor.Err()
}

func GetOrderDataMonthly(ctx context.Context, db *database.DB) ([]*model.OrderDataForLineGraphData, error) {
	ordersCollection := db.GetCollection("order")
	now := time.Now().UTC()

	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{
			{Key: "createdAt", Value: bson.D{
				{Key: "$gte", Value: startOfMonth},
				{Key: "$lt", Value: endOfMonth},
			}},
		}},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "day", Value: bson.D{{Key: "$dayOfMonth", Value: "$createdAt"}}},
			}},
			{Key: "totalOrders", Value: bson.D{{Key: "$sum", Value: 1}}},
		}},
	}

	sortStage := bson.D{
		{Key: "$sort", Value: bson.D{
			{Key: "_id.day", Value: 1},
		}},
	}

	pipeline := mongo.Pipeline{matchStage, groupStage, sortStage}

	cursor, err := ordersCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	results := make(map[int]int)
	for cursor.Next(ctx) {
		var result struct {
			ID          struct{ Day int } `bson:"_id"`
			TotalOrders int               `bson:"totalOrders"`
		}

		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}

		results[result.ID.Day] = result.TotalOrders
	}

	var finalResults []*model.OrderDataForLineGraphData
	daysInMonth := endOfMonth.AddDate(0, 0, -1).Day()

	for day := 1; day <= daysInMonth; day++ {
		var totalOrdersPtr *int

		if day <= now.Day() {
			if totalOrders, ok := results[day]; ok {
				totalOrdersPtr = new(int)
				*totalOrdersPtr = totalOrders
			} else {
				totalOrdersPtr = new(int)
				*totalOrdersPtr = 0
			}
		} else {
			totalOrdersPtr = nil
		}

		finalResults = append(finalResults, &model.OrderDataForLineGraphData{
			Date:        fmt.Sprintf("%d", day), 
			TotalOrders: totalOrdersPtr,
		})
	}

	// Return the final results
	return finalResults, cursor.Err()
}
