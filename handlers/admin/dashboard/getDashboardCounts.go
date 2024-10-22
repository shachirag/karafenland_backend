package dashboard

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
)

func GetDashboardData(ctx context.Context, db *database.DB) (*model.GetDashboardData, error) {

	var (
		drinkColl        = db.GetCollection("drink")
		bottleColl       = db.GetCollection("bottle")
		adminEarningColl = db.GetCollection("adminEarning")
	)

	drinkFilter := bson.M{
		"isDeleted": false,
	}

	bottleFilter := bson.M{
		"isDeleted": false,
	}

	earningFilter := bson.M{}

	var adminEarning entity.AdminEarningsEntity
	err := adminEarningColl.FindOne(ctx, earningFilter).Decode(&adminEarning)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	drinkCount, err1 := drinkColl.CountDocuments(ctx, drinkFilter)
	bottleCount, err2 := bottleColl.CountDocuments(ctx, bottleFilter)

	if err1 != nil || err2 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	return &model.GetDashboardData{
		TotalDrinks:  int(drinkCount),
		TotalBottles: int(bottleCount),
		TotalRevenue: adminEarning.TotalEarnings,
	}, nil
}
