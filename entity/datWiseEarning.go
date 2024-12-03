package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DateWiseEarningsEntity struct {
	Id         primitive.ObjectID `json:"id" bson:"_id"`
	Date       time.Time          `json:"date" bson:"date"`
	EmployeeId primitive.ObjectID `json:"employeeId" bson:"employeeId"`
	Earnings   float64            `json:"earnings" bson:"earnings"`
	CreatedAt  time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt  time.Time          `json:"updatedAt" bson:"updatedAt"`
}
