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
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func EmployeeForgotPassword(ctx context.Context, db *database.DB, sesClient *ses.Client, input model.ForgotPasswordRequestInput) (*model.Response, error) {
	var (
		employeeColl = db.GetCollection("employee")
		otpColl      = db.GetCollection("otp")
		employee     entity.EmployeeEntity
	)

	smallEmail := strings.ToLower(input.Email)
	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	err := employeeColl.FindOne(ctx, filter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("employee not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the employee.")
	}

	// otp := utils.Generate6DigitOtp()
	otp := "111111"

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to store OTP in the database")
	}

	_, err = utils.SendForgotPasswordEmail(sesClient, employee.Email, otp, employee.FirstName+" "+employee.LastName)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Otp Sent Successfully",
	}, nil
}
