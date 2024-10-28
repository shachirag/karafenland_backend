package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderEntity struct {
	ID             primitive.ObjectID `json:"id" bson:"_id"`
	OrderID        string             `json:"orderId" bson:"orderId"`
	CounterDetails CounterDetails     `json:"counterDetails" bson:"counterDetails"`
	Items          []Item             `json:"items" bson:"items"`
	OrderPrice     OrderPrice         `json:"orderPrice" bson:"orderPrice"`
	Status         string             `json:"status" bson:"status"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type CounterDetails struct {
	CounterName   string             `json:"counterName" bson:"counterName"`
	EmployeeID    primitive.ObjectID `json:"employeeId" bson:"employeeId"`
	EmployeeName  string             `json:"employeeName" bson:"employeeName"`
	EmployeeEmail string             `json:"employeeEmail" bson:"employeeEmail"`
	Image         string             `json:"image" bson:"image"`
}

type Item struct {
	ID            primitive.ObjectID `json:"id" bson:"id"`
	Quantity      int32              `json:"quantity" bson:"quantity"`
	Type          string             `json:"type" bson:"type"`
	BottleDetails *BottleDetails     `json:"bottleDetails,omitempty" bson:"bottleDetails,omitempty"`
	DrinkDetails  *DrinkDetails      `json:"drinkDetails,omitempty" bson:"drinkDetails,omitempty"`
	ItemPrice     ItemPrice          `json:"itemPrice" bson:"itemPrice"`
}

type BottleDetails struct {
	ID   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type DrinkDetails struct {
	ID    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Image string             `json:"image" bson:"image"`
}

type ItemPrice struct {
	TotalPrice float64 `json:"totalPrice" bson:"totalPrice"`
}

type OrderPrice struct {
	MannualPrice float64 `json:"mannualPrice" bson:"mannualPrice"`
	TotalPrice float64 `json:"totalPrice" bson:"totalPrice"`
}
