package auth

// import (
// 	"context"
// 	"karafenland_backend/database"
// 	"karafenland_backend/entity"
// 	"karafenland_backend/graph/model"
// 	"strings"

// 	"github.com/vektah/gqlparser/v2/gqlerror"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// func AdminVerifyOtpForResetPassword(ctx context.Context, db *database.DB, input model.VerifyOtpForResetPasswordRequestInput) (*model.Response, error) {

// 	var (
// 		otpColl = db.GetCollection("otp")
// 		otp     entity.OtpEntity
// 	)

// 	if input.Otp == "" {
// 		return nil, gqlerror.Errorf("OTP is required")
// 	}

// 	smallEmail := strings.ToLower(input.Email)
// 	filter := bson.M{
// 		"email": smallEmail,
// 	}

// 	err := otpColl.FindOne(ctx, filter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otp)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return nil, gqlerror.Errorf("Invalid Otp")
// 		}
// 		return nil, gqlerror.Errorf("An error occurred while fetching the otp: " + err.Error())
// 	}

// 	if input.Otp != otp.Otp {
// 		return nil, gqlerror.Errorf("Otp does not match")
// 	}

// 	return &model.Response{
// 		Message: "Otp Verified Successfully",
// 	}, nil
// }
