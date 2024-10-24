package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EmployeeEntity struct {
	Id              primitive.ObjectID `json:"id" bson:"_id"`
	FirstName       string             `json:"firstName" bson:"firstName"`
	LastName        string             `json:"lastName" bson:"lastName"`
	Email           string             `json:"email" bson:"email"`
	Image           string             `json:"image" bson:"image"`
	Password        string             `json:"password" bson:"password"`
	CounterAssigned *string            `json:"counterAssigned,omitempty" bson:"counterAssigned,omitempty"`
	TotalEarnings   float64            `json:"totalEarnings" bson:"totalEarnings"`
	IsDeleted       bool               `json:"isDeleted" bson:"isDeleted"`
	CreatedAt       time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt" bson:"updatedAt"`
}
