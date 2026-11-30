package service

import (
	"context"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

var (
	appointmentTypes    = map[string]bool{"consultation": true, "first_fitting": true, "progress_fitting": true, "final_fitting": true, "pickup": true}
	createStatuses      = map[string]bool{"needs_confirmation": true, "confirmed": true}
	updateStatuses      = map[string]bool{"needs_confirmation": true, "confirmed": true, "completed": true, "cancelled": true}
	errNotesTooLong     = model.BadRequest("notes must be shorter than or equal to 5000 characters")
	errInvalidScheduled = model.BadRequest("scheduledAt must be a valid ISO 8601 date string with a timezone")
)

func (s *Service) ListAppointments(ctx context.Context, businessID string) ([]*model.AppointmentListItem, error) {
	return s.repo.ListAppointments(ctx, businessID)
}

func (s *Service) CreateAppointment(ctx context.Context, businessID, userID string, in *model.CreateAppointmentRequest) (*model.Appointment, error) {
	if !IsUUID(in.CustomerID) {
		return nil, model.BadRequest("customerId must be a UUID")
	}
	if in.OrderID != nil && !IsUUID(*in.OrderID) {
		return nil, model.BadRequest("orderId must be a UUID")
	}
	if in.GarmentID != nil && !IsUUID(*in.GarmentID) {
		return nil, model.BadRequest("garmentId must be a UUID")
	}
	if !appointmentTypes[in.Type] {
		return nil, model.BadRequest("type must be one of the following values: consultation, first_fitting, progress_fitting, final_fitting, pickup")
	}
	status := "needs_confirmation"
	if in.Status != nil {
		if !createStatuses[*in.Status] {
			return nil, model.BadRequest("status must be one of the following values: needs_confirmation, confirmed")
		}
		status = *in.Status
	}
	if in.Notes != nil && len(*in.Notes) > 5000 {
		return nil, errNotesTooLong
	}
	scheduledAt, ok := parseISOWithZone(in.ScheduledAt)
	if !ok {
		return nil, errInvalidScheduled
	}
	if in.GarmentID != nil && in.OrderID == nil {
		return nil, model.BadRequest("An appointment garment must belong to a linked order.")
	}

	exists, err := s.repo.CustomerExists(ctx, businessID, in.CustomerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, model.NotFound("Customer not found.")
	}

	if in.OrderID != nil {
		ownerID, err := s.repo.GetOrderCustomerID(ctx, businessID, *in.OrderID)
		if err != nil {
			return nil, err
		}
		if ownerID == "" || ownerID != in.CustomerID {
			return nil, model.BadRequest("The selected order must belong to the selected customer.")
		}
	}
	if in.GarmentID != nil {
		found, err := s.repo.GarmentBelongsToOrder(ctx, businessID, *in.GarmentID, *in.OrderID, in.CustomerID)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, model.NotFound("Garment not found.")
		}
	}

	return s.repo.CreateAppointment(ctx, model.NewAppointment{
		BusinessID:  businessID,
		CustomerID:  in.CustomerID,
		OrderID:     in.OrderID,
		GarmentID:   in.GarmentID,
		Type:        in.Type,
		ScheduledAt: scheduledAt,
		Status:      status,
		Notes:       normalizeOptionalText(in.Notes),
		CreatedBy:   userID,
	})
}

func (s *Service) UpdateAppointment(ctx context.Context, businessID, appointmentID string, in *model.UpdateAppointmentRequest) (*model.Appointment, error) {
	if in.Status != nil && !updateStatuses[*in.Status] {
		return nil, model.BadRequest("status must be one of the following values: needs_confirmation, confirmed, completed, cancelled")
	}
	var scheduledAt *time.Time
	if in.ScheduledAt != nil {
		t, ok := parseISOWithZone(*in.ScheduledAt)
		if !ok {
			return nil, errInvalidScheduled
		}
		scheduledAt = &t
	}
	if in.Notes.Set && in.Notes.Val != nil && len(*in.Notes.Val) > 5000 {
		return nil, errNotesTooLong
	}
	if in.Status == nil && in.ScheduledAt == nil && !in.Notes.Set {
		return nil, model.BadRequest("Provide at least one field to update.")
	}

	appt, err := s.repo.UpdateAppointment(ctx, businessID, appointmentID, model.AppointmentUpdate{
		Status:      in.Status,
		ScheduledAt: scheduledAt,
		NotesSet:    in.Notes.Set,
		Notes:       normalizeOptionalText(in.Notes.Val),
	})
	if err != nil {
		return nil, err
	}
	if appt == nil {
		return nil, model.NotFound("Appointment not found.")
	}
	return appt, nil
}
