package utils

import (
	"context"
	"karafenland_backend/database"
	"karafenland_backend/entity"
	"karafenland_backend/middleware"

	"github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ExtractClaimsFromContext(ctx context.Context) (jwt.MapClaims, error) {
	claims, ok := ctx.Value(middleware.UserClaimsKey).(jwt.MapClaims)
	if !ok {
		return nil, gqlerror.Errorf("no claims found in context")
	}
	return claims, nil
}

func ExtractEmployeeFromContext(ctx context.Context, db *database.DB) (*entity.EmployeeEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	employeeIDHex, ok := claims["sub"].(string)
	if !ok {
		return nil, gqlerror.Errorf("employee ID not found in token claims")
	}

	employeeID, err := primitive.ObjectIDFromHex(employeeIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid employee ID format in token claims")
	}

	var employee entity.EmployeeEntity
	employeeColl := db.GetCollection("employee")
	err = employeeColl.FindOne(ctx, bson.M{"_id": employeeID}).Decode(&employee)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch employee details: " + err.Error())
	}

	return &employee, nil
}

func ExtractAdminFromContext(ctx context.Context, db *database.DB) (*entity.AdminEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	adminIDHex, ok := claims["sub"].(string)
	if !ok {
		return nil, gqlerror.Errorf("admin ID not found in token claims")
	}

	adminID, err := primitive.ObjectIDFromHex(adminIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid admin ID format in token claims")
	}

	var admin entity.AdminEntity
	adminColl := db.GetCollection("employee")
	err = adminColl.FindOne(ctx, bson.M{"_id": adminID}).Decode(&admin)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch admin details: " + err.Error())
	}

	return &admin, nil
}
