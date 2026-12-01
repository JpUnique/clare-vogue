package model

import (
	"encoding/json"
	"time"
)

type ClientStory struct {
	ID         string    `json:"id"`
	BusinessID string    `json:"businessId"`
	CustomerID string    `json:"customerId"`
	OrderID    string    `json:"orderId"`
	GarmentID  string    `json:"garmentId"`
	MediaID    string    `json:"mediaId"`
	Rating     int       `json:"rating"`
	Feedback   string    `json:"feedback"`
	CreatedBy  string    `json:"createdBy"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ClientStoryListItem struct {
	ID             string    `json:"id"`
	CustomerID     string    `json:"customerId"`
	CustomerName   string    `json:"customerName"`
	OrderID        string    `json:"orderId"`
	OrderReference string    `json:"orderReference"`
	GarmentID      string    `json:"garmentId"`
	GarmentName    string    `json:"garmentName"`
	MediaID        string    `json:"mediaId"`
	Rating         int       `json:"rating"`
	Feedback       string    `json:"feedback"`
	CreatedAt      time.Time `json:"createdAt"`
	VideoAvailable bool      `json:"videoAvailable"`
}

type StoryGarment struct {
	ID         string
	OrderID    string
	CustomerID string
}

type StoryMedia struct {
	ID        string
	GarmentID string
	Status    string
}

type NewClientStory struct {
	BusinessID string
	CustomerID string
	OrderID    string
	GarmentID  string
	MediaID    string
	Rating     int
	Feedback   string
	CreatedBy  string
}

type CreateClientStoryRequest struct {
	OrderID   string      `json:"orderId"`
	GarmentID string      `json:"garmentId"`
	MediaID   string      `json:"mediaId"`
	Rating    json.Number `json:"rating"`
	Feedback  *string     `json:"feedback"`
}
