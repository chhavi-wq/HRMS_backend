
package onboarding

import (
	"context"

	"github.com/google/uuid"
)

type OnboardingService interface {
	GetFullProfile(
		ctx context.Context,
		employeeID uuid.UUID,
	) (*OnboardingProfileDTO, error)

	UpdatePrimaryDetails(
		ctx context.Context,
		employeeID uuid.UUID,
		req *PrimaryDetailsRequest,
	) error

	UpdateContact(
		ctx context.Context,
		employeeID uuid.UUID,
		req *ContactRequest,
	) error

	SaveIdentity(
		ctx context.Context,
		employeeID uuid.UUID,
		req *IdentityRequest,
		aesKey []byte,
	) error

	ComputeCompletion(
		ctx context.Context,
		employeeID uuid.UUID,
	) (*CompletionDTO, error)
}

type onboardingService struct {
	repo OnboardingRepo
}

func NewOnboardingService(repo OnboardingRepo) OnboardingService {
	return &onboardingService{
		repo: repo,
	}
}

func (s *onboardingService) GetFullProfile(
	ctx context.Context,
	employeeID uuid.UUID,
) (*OnboardingProfileDTO, error) {
	return s.repo.GetFullProfile(ctx, employeeID)
}

func (s *onboardingService) UpdatePrimaryDetails(
	ctx context.Context,
	employeeID uuid.UUID,
	req *PrimaryDetailsRequest,
) error {
	return s.repo.UpdatePrimaryDetails(ctx, employeeID, req)
}

func (s *onboardingService) UpdateContact(
	ctx context.Context,
	employeeID uuid.UUID,
	req *ContactRequest,
) error {
	return s.repo.UpdateContact(ctx, employeeID, req)
}

func (s *onboardingService) SaveIdentity(
	ctx context.Context,
	employeeID uuid.UUID,
	req *IdentityRequest,
	aesKey []byte,
) error {
	return s.repo.SaveIdentity(ctx, employeeID, req, aesKey)
}

func (s *onboardingService) ComputeCompletion(
	ctx context.Context,
	employeeID uuid.UUID,
) (*CompletionDTO, error) {
	return s.repo.ComputeCompletion(ctx, employeeID)
}
