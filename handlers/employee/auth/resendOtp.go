package auth

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func ResendOtp(ctx context.Context, db *database.DB, sesClient *ses.Client, input model.ResendOtpRequestInput) (*model.Response, error) {

	var (
		otpColl = db.GetCollection("otp")
		otpData entity.OtpEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email": smallEmail,
	}

	err := otpColl.FindOne(ctx, filter).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("no otp found: " + err.Error())
		}
		return nil, gqlerror.Errorf("Failed to get otp: " + err.Error())
	}

	newOtp := "111111"
	// newOtp := utils.Generate6DigitOtp()

	otpData.Otp = newOtp
	otpData.CreatedAt = time.Now().UTC()

	update := bson.M{
		"$set": bson.M{
			"otp":       newOtp,
			"createdAt": otpData.CreatedAt,
		},
	}

	_, err = otpColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("failed to update otp")
	}

	_, err = utils.SendForgotPasswordEmail(sesClient, smallEmail, newOtp, "User")
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	// err = utils.SendForgotPasswordEmailInZepto(smallEmail, "User", newOtp)
	// if err != nil {
	// 	return nil, gqlerror.Errorf("Internal server error while sending the email")
	// }

	return &model.Response{
		Message: "password resent successfully",
	}, nil
}
