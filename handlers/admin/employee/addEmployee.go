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
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func AddEmployee(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.EmployeeRequestInput) (*model.Response, error) {
	var (
		employeeColl = db.GetCollection("employee")
		employee     entity.EmployeeEntity
	)

	smallEmail := strings.ToLower(data.Email)

	existsFilter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	employeeCounts, err := employeeColl.CountDocuments(ctx, existsFilter)
	if err != nil {
		return nil, gqlerror.Errorf("failed to count employees")
	}

	if employeeCounts > 0 {
		return nil, gqlerror.Errorf("email is already in use")
	}

	var imageUrl string
	if data.Photo != nil {
		imageFile := data.Photo.File
		fileHeader := data.Photo.Filename

		fileExtension := filepath.Ext(fileHeader)

		logoFileName := fmt.Sprintf("employee/%v%v", primitive.NewObjectID().Hex(), fileExtension)

		imageUrl, err = utils.UploadToS3(logoFileName, imageFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to uplaod Photo")
		}
	}

	var hashedPassword, plainTextPassword string
	if data.CounterAssigned != nil {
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
		hashedPassword = ""
	}

	id := primitive.NewObjectID()

	employee = entity.EmployeeEntity{
		Id:              id,
		FirstName:       data.FirstName,
		LastName:        data.LastName,
		Email:           smallEmail,
		Password:        hashedPassword,
		CounterAssigned: data.CounterAssigned,
		Image:           imageUrl,
		IsDeleted:       false,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	_, err = employeeColl.InsertOne(ctx, employee)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert employee")
	}

	if data.CounterAssigned != nil {
		_, err = utils.SendPasswordEmail(sesClient, smallEmail, plainTextPassword, data.FirstName+" "+data.LastName)
		if err != nil {
			return nil, gqlerror.Errorf("Internal server error while sending the email")
		}
		// err = utils.SendEmployeePasswordEmailInZepto(smallEmail, data.FirstName+" "+data.LastName, plainTextPassword)
		// if err != nil {
		// 	return nil, gqlerror.Errorf("Internal server error while sending the email")
		// }
	}

	return &model.Response{
		Message: "Employee Saved Successfully",
	}, nil
}
