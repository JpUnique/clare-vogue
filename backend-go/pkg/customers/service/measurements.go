package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
)

func (s *Service) AddMeasurementSet(ctx context.Context, businessID, userID, customerID string, in *model.CreateMeasurementSetRequest) (*model.MeasurementSet, error) {
	v, err := validateMeasurementRequest(in)
	if err != nil {
		return nil, err
	}
	customJSON, err := json.Marshal(v.custom)
	if err != nil {
		return nil, err
	}

	exists, archived, err := s.repo.GetCustomerArchiveState(ctx, businessID, customerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, model.ErrMeasurementNotFound
	}
	if archived {
		return nil, model.ErrMeasurementArchived
	}

	templateVersion := "ladies-dress-v1"
	if in.TemplateVersion != nil {
		templateVersion = *in.TemplateVersion
	}
	var notes *string
	if in.Notes != nil {
		if trimmed := strings.TrimSpace(*in.Notes); trimmed != "" {
			notes = &trimmed
		}
	}

	return s.repo.CreateMeasurementSet(ctx, model.NewMeasurementSet{
		BusinessID: businessID, CustomerID: customerID, MeasuredAt: v.measuredAt, Unit: in.Unit,
		TemplateVersion: templateVersion, Bust: in.Bust, Waist: in.Waist, Hips: in.Hips,
		ShoulderWidth: in.ShoulderWidth, ShoulderToWaist: in.ShoulderToWaist, SleeveLength: in.SleeveLength,
		Armhole: in.Armhole, DesiredDressLength: in.DesiredDressLength,
		CustomMeasurements: customJSON, Notes: notes, CreatedBy: userID,
	})
}

func (s *Service) ListMeasurementSets(ctx context.Context, businessID, customerID string) ([]*model.MeasurementSet, error) {
	exists, _, err := s.repo.GetCustomerArchiveState(ctx, businessID, customerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, model.ErrMeasurementNotFound
	}
	return s.repo.ListMeasurementSets(ctx, businessID, customerID)
}
