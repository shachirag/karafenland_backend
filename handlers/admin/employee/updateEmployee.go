package employee

import (
	"context"
	"fmt"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"karafenland_backend/utils"
	"math/rand"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func EditEmployee(ctx context.Context, db *database.DB, sesClient *ses.Client, employeeId string, input model.EditEmployeeRequestInput) (*model.Response, error) {
	var employeeColl = db.GetCollection("employee")

	employeeObjID, err := primitive.ObjectIDFromHex(employeeId)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid employee Id")
	}

	var employee entity.EmployeeEntity
	err = employeeColl.FindOne(ctx, bson.M{"_id": employeeObjID}).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("employee not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch employee")
	}

	var photoURL string
	if input.NewPhoto != nil {
		file := input.NewPhoto.File
		fileHeader := input.NewPhoto.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("employee/%v-pic%v", id.Hex(), fileExtension)

		photoURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		photoURL = input.OldPhoto
	}

	var hashedPassword, plainTextPassword string
	if input.CounterAssigned != nil && *input.CounterAssigned != *employee.CounterAssigned {
		password := make([]byte, 8)
		for i := range password {
			password[i] = charset[rand.Intn(len(charset))]
		}

		plainTextPassword = string(password)

		hashedBytes, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to hash password")
		}
		hashedPassword = string(hashedBytes)
	} else {
		hashedPassword = employee.Password
	}

	update := bson.M{
		"$set": bson.M{
			"firstName":       input.FirstName,
			"lastName":        input.LastName,
			"counterAssigned": input.CounterAssigned,
			"password":        hashedPassword,
			"image":           photoURL,
			"updatedAt":       time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := employeeColl.UpdateOne(sessCtx, bson.M{"_id": employeeObjID}, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update employee")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No employee found")
		}

		orderFilter := bson.M{
			"counterDetails.employeeId": employeeObjID,
		}

		orderUpdate := bson.M{
			"$set": bson.M{
				"counterDetails.name":  input.FirstName + " " + input.LastName,
				"counterDetails.image": photoURL,
				"counterName":          input.CounterAssigned,
			},
		}

		_, err = employeeColl.UpdateOne(sessCtx, orderFilter, orderUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Failed to update order")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	if input.CounterAssigned != nil && employee.CounterAssigned != input.CounterAssigned {
		_, err = utils.SendPasswordEmail(sesClient, employee.Email, plainTextPassword, employee.FirstName+" "+employee.LastName)
		if err != nil {
			return nil, gqlerror.Errorf("Internal server error while sending the email")
		}
		// err = utils.SendEmployeePasswordEmailInZepto(employee.Email, employee.FirstName+" "+employee.LastName, plainTextPassword)
		// if err != nil {
		// 	return nil, gqlerror.Errorf("Internal server error while sending the email")
		// }
	}

	return &model.Response{
		Message: "Employee Updated Successfully",
	}, nil
}
