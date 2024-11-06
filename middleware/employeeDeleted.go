package middleware

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"karafenland_backend/database"
	"karafenland_backend/entity"

	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func EmployeeDeletedMiddleware(db *database.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			http.Error(w, "Bearer token is required", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(os.Getenv("JWT_SECRET_KEY")), nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			http.Error(w, "Failed to parse token claims", http.StatusUnauthorized)
			return
		}

		eId, ok := claims["sub"].(string)
		if !ok {
			http.Error(w, "Invalid employee ID in token claims", http.StatusUnauthorized)
			return
		}

		employeeId, err := primitive.ObjectIDFromHex(eId)
		if err != nil {
			http.Error(w, "Invalid employee ID", http.StatusUnauthorized)
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			http.Error(w, "Role not found in token claims", http.StatusUnauthorized)
			return
		}

		if strings.ToLower(role) == "employee" {
			employeeDoc := entity.EmployeeEntity{}
			filter := bson.M{"_id": employeeId}
			err = db.GetCollection("employee").FindOne(r.Context(), filter).Decode(&employeeDoc)
			if err != nil {
				if err == mongo.ErrNoDocuments {
					http.Error(w, "No employee found", http.StatusNotFound)
					return
				}
				http.Error(w, "Error getting employee", http.StatusInternalServerError)
				return
			}

			if employeeDoc.IsDeleted {
				http.Error(w, "The employee account is deleted. You cannot proceed.", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
