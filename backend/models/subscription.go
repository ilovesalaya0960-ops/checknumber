package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Subscription struct {
	ID             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	PhoneNumber    string             `json:"phone_number" bson:"phone_number"`
	Category       string             `json:"category" bson:"category"`
	Carrier        string             `json:"carrier" bson:"carrier"`
	Promotion      string             `json:"promotion" bson:"promotion"`
	Price          float64            `json:"price" bson:"price"`
	StartDate      time.Time          `json:"start_date" bson:"start_date"`
	ExpiryDate     time.Time          `json:"expiry_date" bson:"expiry_date"`
	SimExpiryDate  time.Time          `json:"sim_expiry_date" bson:"sim_expiry_date"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
}

// Categories for subscriptions
var Categories = []string{
	"เบอร์หลัก",
	"เบอร์สำรอง",
	"เบอร์ลูกค้า",
	"เบอร์ใช้งานแคมเปญ",
	"เบอร์ขาย",
	"เบอร์โปรเสริม",
	"เบอร์ IoT",
	"เบอร์แอดมิน",
	"เบอร์ซัพพอร์ต",
	"เบอร์ทดลอง",
}

// Carriers
var Carriers = []string{
	"AIS",
	"TRUE",
	"DTAC",
	"NT",
}