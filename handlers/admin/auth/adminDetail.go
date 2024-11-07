package auth

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func Admin(ctx context.Context, db *database.DB) (*model.AdminLoginResponse, error) {

	var admin entity.AdminEntity

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to extract admin from context")
	}

	filter := bson.M{
		"_id": adminData.Id,
	}

	err = db.GetCollection("admin").FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("no admin found")
		}
		return nil, gqlerror.Errorf("Failed to get admin")
	}

	return &model.AdminLoginResponse{
		ID:        admin.Id.Hex(),
		FirstName: admin.FirstName,
		LastName:  admin.LastName,
		Email:     admin.Email,
		Photo:     admin.Image,
		Token:     "",
		Role:      "admin",
	}, nil

}
