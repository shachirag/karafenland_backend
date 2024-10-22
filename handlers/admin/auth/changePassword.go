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
	"golang.org/x/crypto/bcrypt"
)

func AdminChangePassword(ctx context.Context, db *database.DB, input model.ChangePasswordRequestInput) (*model.Response, error) {

	var (
		adminColl = db.GetCollection("admin")
		admin     entity.AdminEntity
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id": adminData.Id,
	}

	err = adminColl.FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("admin not found")
		}
		return nil, gqlerror.Errorf("Error finding admin")
	}

	if input.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(input.CurrentPassword))
		if err != nil {
			return nil, gqlerror.Errorf("Current Password is Incorrect")
		}
	}

	if input.NewPassword != input.ConfirmPassword {
		return nil, gqlerror.Errorf("New password and confirm password do not match")
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), 6)
	if err != nil {
		return nil, gqlerror.Errorf("failed to generate hash password")
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := adminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("failed to change password")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("user not found")
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
