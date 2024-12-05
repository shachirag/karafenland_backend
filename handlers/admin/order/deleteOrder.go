package order

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func DeleteOrder(ctx context.Context, db *database.DB, orderId string) (*model.Response, error) {

	orderObjId, err := primitive.ObjectIDFromHex(orderId)
	if err != nil {
		return nil, gqlerror.Errorf("failed to covert objectId")
	}

	filter := bson.M{
		"_id": orderObjId,
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		var order entity.OrderEntity
		err = db.GetCollection("order").FindOne(sessCtx, filter).Decode(&order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get order")
		}

		var employee entity.EmployeeEntity
		employeeFilter := bson.M{
			"_id": order.CounterDetails.EmployeeID,
		}

		err = db.GetCollection("employee").FindOne(sessCtx, employeeFilter).Decode(&employee)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get employee")
		}

		employeeEarningUpdate := bson.M{
			"$set": bson.M{
				"totalEarnings": employee.TotalEarnings - order.OrderPrice.TotalPrice,
			},
		}

		_, err = db.GetCollection("employee").UpdateOne(sessCtx, employeeFilter, employeeEarningUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("failed to delete order")
		}

		startOfDay := order.CreatedAt.Truncate(24 * time.Hour)
		endOfDay := startOfDay.Add(24 * time.Hour)

		dateWiseEarningFilter := bson.M{
			"date": bson.M{
				"$gte": startOfDay,
				"$lt":  endOfDay,
			},
			"employeeId": order.CounterDetails.EmployeeID,
		}

		var dateWiseEarning entity.DateWiseEarningsEntity
		err = db.GetCollection("dateWiseEarning").FindOne(sessCtx, dateWiseEarningFilter).Decode(&dateWiseEarning)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get employee")
		}

		dateWiseEarningUpdate := bson.M{
			"$set": bson.M{
				"earnings": dateWiseEarning.Earnings - order.OrderPrice.TotalPrice,
			},
		}

		_, err = db.GetCollection("dateWiseEarning").UpdateOne(sessCtx, dateWiseEarningFilter, dateWiseEarningUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("failed to update earning in datewise collection")
		}

		_, err = db.GetCollection("order").DeleteOne(sessCtx, filter)
		if err != nil {
			return nil, gqlerror.Errorf("failed to delete order")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Order deleted Succesfully",
	}, nil

}
