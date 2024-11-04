package auth

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/graph/model"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func EmployeeLogin(ctx context.Context, db *database.DB, input model.EmployeeLoginInput) (*model.EmployeeLoginResponse, error) {
	var (
		adminColl    = db.GetCollection("admin")
		employeeColl = db.GetCollection("employee")
		admin        entity.AdminEntity
		employee     entity.EmployeeEntity
	)

	err := adminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}}).Decode(&admin)
	role := ""

	if err != nil {
		err = employeeColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": input.Email, "$options": "i"}, "isDeleted": false}).Decode(&employee)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("no employee found")
			}
			return nil, gqlerror.Errorf("internal server error while fetching the email")
		}
		role = "employee"
	} else {
		role = "admin"
	}

	if role == "admin" {
		err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(input.Password)))
		if err != nil {
			return nil, gqlerror.Errorf("invalid credentials for admin")
		}
	} else {
		err = bcrypt.CompareHashAndPassword([]byte(employee.Password), []byte(strings.TrimSpace(input.Password)))
		if err != nil {
			return nil, gqlerror.Errorf("invalid credentials for employee")
		}
	}

	claims := jtoken.MapClaims{}
	var month time.Duration = time.Hour * 24 * 30

	if role == "admin" {
		claims = jtoken.MapClaims{
			"sub":   admin.Id,
			"email": admin.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	} else {
		claims = jtoken.MapClaims{
			"sub":   employee.Id,
			"email": employee.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)

	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return nil, gqlerror.Errorf("failed to generate token")
	}

	var responseData model.EmployeeLoginResponse
	switch role {
	case "admin":
		responseData = model.EmployeeLoginResponse{
			ID:        admin.Id.Hex(),
			FirstName: admin.FirstName,
			LastName:  admin.LastName,
			Email:     admin.Email,
			Photo:     admin.Image,
			Role:      role,
			Token:     _token,
		}
	case "employee":
		responseData = model.EmployeeLoginResponse{
			ID:              employee.Id.Hex(),
			FirstName:       employee.FirstName,
			LastName:        employee.LastName,
			Email:           employee.Email,
			Photo:           employee.Image,
			Role:            role,
			CounterAssigned: employee.CounterAssigned,
			Token:           _token,
		}
	}

	return &responseData, nil
}
