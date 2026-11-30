package service

import (
	"context"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

func (s *Service) ListClientStories(ctx context.Context, businessID string) ([]*model.ClientStoryListItem, error) {
	return s.repo.ListClientStories(ctx, businessID)
}

func (s *Service) CreateClientStory(ctx context.Context, businessID, userID string, in *model.CreateClientStoryRequest) (*model.ClientStory, error) {
	if !IsUUID(in.OrderID) {
		return nil, model.BadRequest("orderId must be a UUID")
	}
	if !IsUUID(in.GarmentID) {
		return nil, model.BadRequest("garmentId must be a UUID")
	}
	if !IsUUID(in.MediaID) {
		return nil, model.BadRequest("mediaId must be a UUID")
	}
	rating, err := in.Rating.Int64()
	if err != nil {
		return nil, model.BadRequest("rating must be an integer number")
	}
	if rating < 1 {
		return nil, model.BadRequest("rating must not be less than 1")
	}
	if rating > 5 {
		return nil, model.BadRequest("rating must not be greater than 5")
	}
	if in.Feedback == nil {
		return nil, model.BadRequest("feedback must be a string")
	}
	if len(*in.Feedback) > 5000 {
		return nil, model.BadRequest("feedback must be shorter than or equal to 5000 characters")
	}
	feedback := strings.TrimSpace(*in.Feedback)
	if feedback == "" {
		return nil, model.BadRequest("Customer feedback cannot be empty.")
	}

	garment, err := s.repo.GetStoryGarment(ctx, businessID, in.GarmentID)
	if err != nil {
		return nil, err
	}
	if garment == nil || garment.OrderID != in.OrderID {
		return nil, model.NotFound("Garment or order was not found.")
	}

	media, err := s.repo.GetStoryMedia(ctx, businessID, in.MediaID)
	if err != nil {
		return nil, err
	}
	if media == nil || media.GarmentID != garment.ID {
		return nil, model.NotFound("Garment video was not found.")
	}
	if media.Status != "available" {
		return nil, model.BadRequest("Complete the private video upload before recording a client story.")
	}

	exists, err := s.repo.ClientStoryExistsForMedia(ctx, businessID, media.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, model.Conflict("A client story already exists for this video.")
	}

	story, err := s.repo.CreateClientStory(ctx, model.NewClientStory{
		BusinessID: businessID,
		CustomerID: garment.CustomerID,
		OrderID:    garment.OrderID,
		GarmentID:  garment.ID,
		MediaID:    media.ID,
		Rating:     int(rating),
		Feedback:   feedback,
		CreatedBy:  userID,
	})
	if err != nil {
		return nil, err
	}
	if story == nil {
		return nil, model.Conflict("A client story already exists for this video.")
	}
	return story, nil
}
