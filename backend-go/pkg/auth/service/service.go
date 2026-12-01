package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
	"github.com/jpunique/clare-vogue/backend/pkg/auth/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SignUp(ctx context.Context, req *model.SignUpRequest) (*model.SignUpResult, error) {
	username := strings.TrimSpace(strings.ToLower(req.Username))
	email := strings.TrimSpace(strings.ToLower(req.Email))
	fullName := strings.TrimSpace(req.FullName)
	phone := ""
	if req.Phone != nil {
		phone = strings.TrimSpace(*req.Phone)
	}

	existingEmail, err := s.repo.ResolveEmailByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username availability: %w", err)
	}
	if existingEmail != "" {
		return nil, model.ErrUsernameInUse
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	userID := uuid.New().String()
	if err := s.repo.CreateAccount(ctx, model.NewAccount{
		UserID:       userID,
		Username:     username,
		Email:        email,
		FullName:     fullName,
		Phone:        phone,
		PasswordHash: string(hashedPassword),
	}); err != nil {
		if errors.Is(err, model.ErrUniqueViolation) {
			return nil, model.ErrUsernameTaken
		}
		return nil, fmt.Errorf("failed to create auth account: %w", err)
	}

	return &model.SignUpResult{UserID: userID, ConfirmationRequired: false}, nil
}

func (s *Service) SignIn(ctx context.Context, req *model.SignInRequest) (*model.SignInResult, error) {
	username := strings.TrimSpace(strings.ToLower(req.EmailOrUsername))

	email := username
	if !strings.Contains(username, "@") {
		resolvedEmail, err := s.repo.ResolveEmailByUsername(ctx, username)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve email: %w", err)
		}
		if resolvedEmail == "" {
			return nil, model.ErrInvalidCredentials
		}
		email = resolvedEmail
	}

	account, err := s.repo.GetAccountByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth account: %w", err)
	}
	if account == nil {
		return nil, model.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)); err != nil {
		return nil, model.ErrInvalidCredentials
	}

	return &model.SignInResult{UserID: account.UserID, Username: account.Username, Email: account.Email}, nil
}

func (s *Service) IsUsernameAvailable(ctx context.Context, username string) (bool, error) {
	email, err := s.repo.ResolveEmailByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return false, fmt.Errorf("failed to check username availability: %w", err)
	}
	return email == "", nil
}

// UsernameSignUp mirrors the TypeScript username-sign-up flow: validate, check availability, then register.
func (s *Service) UsernameSignUp(ctx context.Context, req *model.UsernameSignUpRequest) (*model.SignUpResult, error) {
	if err := ValidateUsernameSignUp(req); err != nil {
		return nil, err
	}

	available, err := s.IsUsernameAvailable(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, model.ErrUsernameInUse
	}

	phone := req.Phone
	return s.SignUp(ctx, &model.SignUpRequest{
		Username: req.Username, Email: req.Email, Password: req.Password, FullName: req.FullName, Phone: &phone,
	})
}

// UserBusinessID returns the user's first business membership, or "" when none exists.
func (s *Service) UserBusinessID(ctx context.Context, userID string) (string, error) {
	return s.repo.GetUserBusinessID(ctx, userID)
}
