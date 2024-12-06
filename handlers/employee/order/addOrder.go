
package order

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func AddOrder(ctx context.Context, db *database.DB, data model.OrderRequestInput) (*model.Response, error) {
	var (
		orderColl = db.GetCollection("order")
		order     entity.OrderEntity
	)

	employeeData, err := utils.ExtractEmployeeFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	var bottleObjIDs []primitive.ObjectID
	if data.Bottles != nil {
		for _, bottle := range data.Bottles {
			bottleObjID, err := primitive.ObjectIDFromHex(bottle.ID)
			if err != nil {
				return nil, gqlerror.Errorf("Invalid bottle ID")
			}
			bottleObjIDs = append(bottleObjIDs, bottleObjID)
		}
	}

	var drinkObjIDs []primitive.ObjectID
	if data.Drinks != nil {
		for _, drink := range data.Drinks {
			drinkObjID, err := primitive.ObjectIDFromHex(drink.ID)
			if err != nil {
				return nil, gqlerror.Errorf("Invalid drink ID")
			}
			drinkObjIDs = append(drinkObjIDs, drinkObjID)
		}
	}

	var bottles []entity.BottleEntity
	if len(bottleObjIDs) > 0 {
		cursor, err := db.GetCollection("bottle").Find(ctx, bson.M{"_id": bson.M{"$in": bottleObjIDs}})
		if err != nil {
			return nil, gqlerror.Errorf("Failed to fetch bottle details")
		}
		if err = cursor.All(ctx, &bottles); err != nil {
			return nil, gqlerror.Errorf("Failed to decode bottle cursor")
		}
	}

	var drinks []entity.DrinkEntity
	if len(drinkObjIDs) > 0 {
		cursor, err := db.GetCollection("drink").Find(ctx, bson.M{"_id": bson.M{"$in": drinkObjIDs}})
		if err != nil {
			return nil, gqlerror.Errorf("Failed to fetch drink details")
		}
		if err = cursor.All(ctx, &drinks); err != nil {
			return nil, gqlerror.Errorf("Failed to decode drink cursor")
		}
	}

	var items []entity.Item

	for _, bottleData := range data.Bottles {
		var bottle entity.BottleEntity
		for _, b := range bottles {
			if b.Id.Hex() == bottleData.ID {
				bottle = b
				break
			}
		}

		if bottle.Id.IsZero() {
			return nil, gqlerror.Errorf("Bottle not found")
		}

		item := entity.Item{
			ID:       primitive.NewObjectID(),
			Quantity: int32(bottleData.Quantity),
			Type:     "bottle",
			BottleDetails: &entity.BottleDetails{
				ID:   bottle.Id,
				Name: bottle.Name,
			},
			ItemPrice: entity.ItemPrice{
				TotalPrice: bottleData.ItemPrice,
			},
		}
		items = append(items, item)
	}

	for _, drinkData := range data.Drinks {
		var drink entity.DrinkEntity
		for _, d := range drinks {
			if d.Id.Hex() == drinkData.ID {
				drink = d
				break
			}
		}

		if drink.Id.IsZero() {
			return nil, gqlerror.Errorf("Drink not found")
		}

		item := entity.Item{
			ID:       primitive.NewObjectID(),
			Quantity: int32(drinkData.Quantity),
			Type:     "drink",
			DrinkDetails: &entity.DrinkDetails{
				ID:    drink.Id,
				Name:  drink.Name,
				Image: drink.Image,
			},
			ItemPrice: entity.ItemPrice{
				TotalPrice: drinkData.ItemPrice,
			},
		}
		items = append(items, item)
	}

	counterAssigned := ""
	if employeeData.CounterAssigned != nil {
		counterAssigned = *employeeData.CounterAssigned
	}

	currentCount, err := orderColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count documents")
	}

	orderId := fmt.Sprintf("%06d", currentCount+1)
	id := primitive.NewObjectID()

	order = entity.OrderEntity{
		ID:      id,
		Status:  "paid",
		OrderID: orderId,
		Items:   items,
		CounterDetails: entity.CounterDetails{
			EmployeeID:    employeeData.Id,
			EmployeeName:  employeeData.FirstName + " " + employeeData.LastName,
			Image:         employeeData.Image,
			EmployeeEmail: employeeData.Email,
			CounterName:   counterAssigned,
		},
		OrderPrice: entity.OrderPrice{
			TotalPrice:   data.OrderPrice,
			MannualPrice: data.MannualPrice,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err := orderColl.InsertOne(sessCtx, order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to place order")
		}

		earningFilter := bson.M{}
		var adminEarning entity.AdminEarningsEntity
		err = db.GetCollection("adminEarning").FindOne(sessCtx, earningFilter).Decode(&adminEarning)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get admin earning")
		}

		earningUpdate := bson.M{
			"$set": bson.M{
				"totalEarnings": adminEarning.TotalEarnings + data.OrderPrice,
			},
		}

		_, err = db.GetCollection("adminEarning").UpdateOne(sessCtx, earningFilter, earningUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update admin earnings")
		}

		counterFilter := bson.M{
			"_id": employeeData.Id,
		}
		var counterEarning entity.AdminEarningsEntity
		err = db.GetCollection("employee").FindOne(sessCtx, counterFilter).Decode(&counterEarning)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get counterEarning")
		}

		counterEarningUpdate := bson.M{
			"$set": bson.M{
				"totalEarnings": counterEarning.TotalEarnings + data.OrderPrice,
			},
		}

		_, err = db.GetCollection("employee").UpdateOne(sessCtx, counterFilter, counterEarningUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update counter earnings")
		}

		startOfDay := time.Now().UTC().Truncate(24 * time.Hour)
		endOfDay := startOfDay.Add(24 * time.Hour)

		dateStr := time.Now().UTC()
		dateEarningsFilter := bson.M{
			"date": bson.M{
				"$gte": startOfDay,
				"$lt":  endOfDay,
			},
			"employeeId": employeeData.Id}
		var dateEarnings entity.DateWiseEarningsEntity

		err = db.GetCollection("dateWiseEarning").FindOne(sessCtx, dateEarningsFilter).Decode(&dateEarnings)
		if err != nil {
			dateEarnings = entity.DateWiseEarningsEntity{
				Id:         primitive.NewObjectID(),
				Date:       dateStr,
				EmployeeId: employeeData.Id,
				Earnings:   data.OrderPrice,
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}

			_, err := db.GetCollection("dateWiseEarning").InsertOne(sessCtx, dateEarnings)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to insert date-wise earnings")
			}
		} else {
			dateEarningsUpdate := bson.M{
				"$set": bson.M{
					"earnings": dateEarnings.Earnings + data.OrderPrice,
				},
			}

			_, err = db.GetCollection("dateWiseEarning").UpdateOne(sessCtx, dateEarningsFilter, dateEarningsUpdate)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to update date-wise earnings")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Order Created Successfully",
	}, nil
}
