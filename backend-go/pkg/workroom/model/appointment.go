package model

import (
	"bytes"
	"encoding/json"
	"time"
)

type Appointment struct {
	ID          string    `json:"id"`
	BusinessID  string    `json:"businessId"`
	CustomerID  string    `json:"customerId"`
	OrderID     *string   `json:"orderId"`
	GarmentID   *string   `json:"garmentId"`
	Type        string    `json:"type"`
	ScheduledAt time.Time `json:"scheduledAt"`
	Status      string    `json:"status"`
	Notes       *string   `json:"notes"`
	CreatedBy   string    `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type AppointmentListItem struct {
	ID             string    `json:"id"`
	CustomerID     string    `json:"customerId"`
	CustomerName   string    `json:"customerName"`
	OrderID        *string   `json:"orderId"`
	OrderReference *string   `json:"orderReference"`
	GarmentID      *string   `json:"garmentId"`
	Type           string    `json:"type"`
	ScheduledAt    time.Time `json:"scheduledAt"`
	Status         string    `json:"status"`
	Notes          *string   `json:"notes"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type NewAppointment struct {
	BusinessID  string
	CustomerID  string
	OrderID     *string
	GarmentID   *string
	Type        string
	ScheduledAt time.Time
	Status      string
	Notes       *string
	CreatedBy   string
}

type AppointmentUpdate struct {
	Status      *string
	ScheduledAt *time.Time
	NotesSet    bool
	Notes       *string
}

type CreateAppointmentRequest struct {
	CustomerID  string  `json:"customerId"`
	OrderID     *string `json:"orderId"`
	GarmentID   *string `json:"garmentId"`
	Type        string  `json:"type"`
	ScheduledAt string  `json:"scheduledAt"`
	Status      *string `json:"status"`
	Notes       *string `json:"notes"`
}

type UpdateAppointmentRequest struct {
	Status      *string `json:"status"`
	ScheduledAt *string `json:"scheduledAt"`
	Notes       OptText `json:"notes"`
}

// OptText distinguishes an absent field from an explicit null.
type OptText struct {
	Set bool
	Val *string
}

func (o *OptText) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Val = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	o.Val = &s
	return nil
}
