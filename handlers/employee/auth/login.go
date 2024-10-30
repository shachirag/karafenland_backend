package auth

import (
	"context"
	"errors"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func EmployeeLogin(ctx context.Context, db *database.DB, input model.EmployeeLoginInput) (*model.EmployeeLoginResponse, error) {
	employeeColl := db.GetCollection("employee")

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	var employee entity.EmployeeEntity
	err := employeeColl.FindOne(ctx, filter).Decode(&employee)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid credentials. Please check your email and password.")
		}
		return nil, gqlerror.Errorf("An error occurred while fetching the employee: " + err.Error())
	}

	err = bcrypt.CompareHashAndPassword([]byte(employee.Password), []byte(strings.TrimSpace(input.Password)))
	if err != nil {
		return nil, errors.New("Invalid credentials")
	}

	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil, gqlerror.Errorf("JWT secret key not found.")
	}

	claims := jtoken.MapClaims{
		"sub":   employee.Id,
		"email": employee.Email,
		"role":  "employee",
		"exp":   time.Now().Add(6 * 30 * 24 * time.Hour).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, gqlerror.Errorf("Failed to generate JWT token: " + err.Error())
	}

	return &model.EmployeeLoginResponse{
		ID:              employee.Id.Hex(),
		FirstName:       employee.FirstName,
		LastName:        employee.LastName,
		Email:           employee.Email,
		Photo:           employee.Image,
		CounterAssigned: employee.CounterAssigned,
		Token:           signedToken,
	}, nil
}
