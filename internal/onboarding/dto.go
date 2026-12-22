
package onboarding

import (
	"time"

	"github.com/google/uuid"
)

type OnboardingProfileDTO struct {
	ID         uuid.UUID `json:"id"`
	FullName   *string   `json:"full_name"`
	FirstName  *string   `json:"first_name"`
	LastName   *string   `json:"last_name"`
	Email      *string   `json:"email"`
	DOB        *time.Time `json:"dob"`
	Gender     *string   `json:"gender"`
	BloodGroup *string   `json:"blood_group"`

	Education  []EducationDTO  `json:"education" gorm:"-"`
	Experience []ExperienceDTO `json:"experience" gorm:"-"`
	Addresses  []AddressDTO    `json:"addresses" gorm:"-"`
}

type EducationDTO struct {
	ID              uuid.UUID  `json:"id"`
	InstitutionName *string    `json:"institution_name"`
	Degree          *string    `json:"degree"`
	FieldOfStudy    *string    `json:"field_of_study"`
	StartDate       *time.Time `json:"start_date"`
	EndDate         *time.Time `json:"end_date"`
	Grade           *string    `json:"grade"`
}

type ExperienceDTO struct {
	ID             uuid.UUID  `json:"id"`
	CompanyName    *string    `json:"company_name"`
	JobTitle       *string    `json:"job_title"`
	EmploymentType *string    `json:"employment_type"`
	StartDate      *time.Time `json:"start_date"`
	EndDate        *time.Time `json:"end_date"`
	IsCurrent      *bool      `json:"is_current"`
	Description    *string    `json:"description"`
}

type AddressDTO struct {
	ID           uuid.UUID `json:"id"`
	AddressType  *string   `json:"address_type"`
	AddressLine1 *string   `json:"address_line1"`
	AddressLine2 *string   `json:"address_line2"`
	City         *string   `json:"city"`
	State        *string   `json:"state"`
	Country      *string   `json:"country"`
	PostalCode   *string   `json:"postal_code"`
}

type PrimaryDetailsRequest struct {
	FirstName  *string   `json:"first_name" validate:"required,min=1,max=100"`
	LastName   *string   `json:"last_name" validate:"required,min=1,max=100"`
	DOB        time.Time `json:"dob" validate:"required"`
	Gender     *string   `json:"gender" validate:"required"`
	BloodGroup *string   `json:"blood_group" validate:"required"`
}

type ContactRequest struct {
	PersonalEmail *string `json:"personal_email" validate:"required,email"`
	MobileNo      *string `json:"mobile_no" validate:"required,min=10,max=15"`
	WorkNo        *string `json:"work_no" validate:"omitempty,min=10,max=15"`
}

type IdentityRequest struct {
	DocType   *string `json:"doc_type" validate:"required,oneof=AADHAAR PAN"`
	DocNumber *string `json:"doc_number" validate:"required"`
}

type CompletionDTO struct {
	Sections   map[string]bool `json:"sections"`
	Percentage int             `json:"percentage"`
}
