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
		adminColl    = db.GetCollection("admin")
		employeeColl = db.GetCollection("employee")
		otpColl      = db.GetCollection("otp")
		admin        entity.AdminEntity
		employee     entity.EmployeeEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}}

	var name string

	err := adminColl.FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		err = employeeColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}, "isDeleted": false}).Decode(&employee)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("no employee found")
			}
			return nil, gqlerror.Errorf("internal server error while fetching the email")
		}
		name = employee.FirstName + " " + employee.LastName
	} else {
		name = admin.FirstName + " " + admin.LastName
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
		return nil, gqlerror.Errorf("failed to store otp in database")
	}

	// _, err = utils.SendForgotPasswordEmail(sesClient, smallEmail, otp, name)
	// if err != nil {
	// 	return nil, gqlerror.Errorf("Internal server error while sending the email")
	// }

	err = utils.SendForgotPasswordEmailInZepto(smallEmail, name, otp)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email" + err.Error())
	}

	return &model.Response{
		Message: "Otp Sent Successfully",
	}, nil
}
