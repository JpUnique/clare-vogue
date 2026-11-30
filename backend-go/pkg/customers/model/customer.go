package model

import (
	"encoding/json"
	"time"
)

// Customer is a row of customers.
type Customer struct {
	ID               string
	BusinessID       string
	Name             string
	Phone            *string
	Email            *string
	ArchivedAt       *string
	CreatedAt        string
	UpdatedAt        string
	PreferredContact *string
	InternalNotes    *string
}

type CustomerResponse struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Phone            *string `json:"phone,omitempty"`
	Email            *string `json:"email,omitempty"`
	ArchivedAt       *string `json:"archivedAt,omitempty"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
	PreferredContact *string `json:"preferredContact,omitempty"`
	InternalNotes    *string `json:"internalNotes,omitempty"`
}

type CreateRequest struct {
	Name             string  `json:"name" binding:"required"`
	Phone            *string `json:"phone"`
	Email            *string `json:"email"`
	PreferredContact *string `json:"preferredContact"`
	InternalNotes    *string `json:"internalNotes"`
}

type UpdateRequest struct {
	Name             *string `json:"name"`
	Phone            *string `json:"phone"`
	Email            *string `json:"email"`
	PreferredContact *string `json:"preferredContact"`
	InternalNotes    *string `json:"internalNotes"`
}

type MeasurementSet struct {
	ID                 string          `json:"id"`
	BusinessID         string          `json:"businessId"`
	CustomerID         string          `json:"customerId"`
	MeasuredAt         time.Time       `json:"measuredAt"`
	Unit               string          `json:"unit"`
	TemplateVersion    string          `json:"templateVersion"`
	Bust               *string         `json:"bust"`
	Waist              *string         `json:"waist"`
	Hips               *string         `json:"hips"`
	ShoulderWidth      *string         `json:"shoulderWidth"`
	ShoulderToWaist    *string         `json:"shoulderToWaist"`
	SleeveLength       *string         `json:"sleeveLength"`
	Armhole            *string         `json:"armhole"`
	DesiredDressLength *string         `json:"desiredDressLength"`
	CustomMeasurements json.RawMessage `json:"customMeasurements"`
	Notes              *string         `json:"notes"`
	CreatedBy          string          `json:"createdBy"`
	CreatedAt          time.Time       `json:"createdAt"`
}

type NewMeasurementSet struct {
	BusinessID         string
	CustomerID         string
	MeasuredAt         time.Time
	Unit               string
	TemplateVersion    string
	Bust               *string
	Waist              *string
	Hips               *string
	ShoulderWidth      *string
	ShoulderToWaist    *string
	SleeveLength       *string
	Armhole            *string
	DesiredDressLength *string
	CustomMeasurements json.RawMessage
	Notes              *string
	CreatedBy          string
}

type CustomMeasurement struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type CreateMeasurementSetRequest struct {
	MeasuredAt         string              `json:"measuredAt"`
	Unit               string              `json:"unit"`
	TemplateVersion    *string             `json:"templateVersion"`
	Bust               *string             `json:"bust"`
	Waist              *string             `json:"waist"`
	Hips               *string             `json:"hips"`
	ShoulderWidth      *string             `json:"shoulderWidth"`
	ShoulderToWaist    *string             `json:"shoulderToWaist"`
	SleeveLength       *string             `json:"sleeveLength"`
	Armhole            *string             `json:"armhole"`
	DesiredDressLength *string             `json:"desiredDressLength"`
	CustomMeasurements []CustomMeasurement `json:"customMeasurements"`
	Notes              *string             `json:"notes"`
}
