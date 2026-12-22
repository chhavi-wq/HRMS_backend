
package onboarding

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"go_backend/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OnboardingRepo interface {
	GetFullProfile(
		ctx context.Context,
		employeeID uuid.UUID,
	) (*OnboardingProfileDTO, error)

	UpdatePrimaryDetails(
		ctx context.Context,
		employeeID uuid.UUID,
		req *PrimaryDetailsRequest,
	) error

	ComputeCompletion(
		ctx context.Context,
		employeeID uuid.UUID,
	) (*CompletionDTO, error)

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
}

type onboardingRepo struct {
	db *gorm.DB
}

func NewOnboardingRepo(db *gorm.DB) OnboardingRepo {
	return &onboardingRepo{
		db: db,
	}
}

// 1. Get full employee profile
func (r *onboardingRepo) GetFullProfile(
	ctx context.Context,
	employeeID uuid.UUID,
) (*OnboardingProfileDTO, error) {

	profile := &OnboardingProfileDTO{
		Education:  []EducationDTO{},
		Experience: []ExperienceDTO{},
		Addresses:  []AddressDTO{},
	}

	err := r.db.WithContext(ctx).
		Table("employees").
		Select("id, full_name, first_name, last_name, email, dob, gender, blood_group").
		Where("id = ?", employeeID).
		Take(profile).Error

	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).
		Table("education").
		Select("id, institution_name, degree, field_of_study, start_date, end_date, grade").
		Where("employee_id = ?", employeeID).
		Find(&profile.Education).Error

	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).
		Table("experience").
		Select("id, company_name, job_title, employment_type, start_date, end_date, is_current, description").
		Where("employee_id = ?", employeeID).
		Find(&profile.Experience).Error

	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).
		Table("addresses").
		Select("id, address_type, address_line1, address_line2, city, state, country, postal_code").
		Where("employee_id = ?", employeeID).
		Find(&profile.Addresses).Error

	if err != nil {
		return nil, err
	}

	return profile, nil
}

// 2. Update primary details
func (r *onboardingRepo) UpdatePrimaryDetails(
	ctx context.Context,
	employeeID uuid.UUID,
	req *PrimaryDetailsRequest,
) error {

	if req == nil {
		return fmt.Errorf("primary details request is required")
	}

	firstName := ""
lastName := ""

if req.FirstName != nil {
	firstName = *req.FirstName
}

if req.LastName != nil {
	lastName = *req.LastName
}

fullName := strings.TrimSpace(firstName + " " + lastName)
	result := r.db.WithContext(ctx).
		Table("employees").
		Where("id = ?", employeeID).
		Updates(map[string]interface{}{
			"first_name":  req.FirstName,
			"last_name":   req.LastName,
			"full_name":   fullName,
			"dob":         req.DOB,
			"gender":      req.Gender,
			"blood_group": req.BloodGroup,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("employee not found")
	}

	return nil
}

// 3. Update contact details
func (r *onboardingRepo) UpdateContact(
	ctx context.Context,
	employeeID uuid.UUID,
	req *ContactRequest,
) error {

	if req == nil {
		return fmt.Errorf("contact request is required")
	}

	result := r.db.WithContext(ctx).
		Table("employees").
		Where("id = ?", employeeID).
		Updates(map[string]interface{}{
			"personal_email": req.PersonalEmail,
			"mobile_no":      req.MobileNo,
			"work_no":        req.WorkNo,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("employee not found")
	}

	return nil
}

// 4. Save identity document
// Save identity document
func (r *onboardingRepo) SaveIdentity(
	ctx context.Context,
	employeeID uuid.UUID,
	req *IdentityRequest,
	aesKey []byte,
) error {

	if req == nil {
		return fmt.Errorf("identity request is required")
	}

	encryptedNumber, err := utils.AESEncrypt(*req.DocNumber, aesKey)
	if err != nil {
		return err
	}

	return r.db.WithContext(ctx).
		Table("employee_identity_documents").
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "employee_id"},
				{Name: "doc_type"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"encrypted_doc_number": encryptedNumber,
				"updated_at":           gorm.Expr("NOW()"),
			}),
		}).
		Create(map[string]interface{}{
			"employee_id":          employeeID,
			"doc_type":             req.DocType,
			"encrypted_doc_number": encryptedNumber,
		}).Error
}
// 5. Calculate onboarding completion
func (r *onboardingRepo) ComputeCompletion(
	ctx context.Context,
	employeeID uuid.UUID,
) (*CompletionDTO, error) {

	dto := &CompletionDTO{
		Sections: make(map[string]bool),
	}

	queries := map[string]func(context.Context) (int64, error){

		"primary_details": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("employees").
				Where(
					"id = ? AND first_name IS NOT NULL AND last_name IS NOT NULL AND dob IS NOT NULL AND gender IS NOT NULL AND blood_group IS NOT NULL",
					employeeID,
				).
				Count(&count).Error
			return count, err
		},

		"contact_details": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("employees").
				Where(
					"id = ? AND personal_email IS NOT NULL AND mobile_no IS NOT NULL",
					employeeID,
				).
				Count(&count).Error
			return count, err
		},

		"education": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("education").
				Where("employee_id = ?", employeeID).
				Count(&count).Error
			return count, err
		},

		"experience": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("experience").
				Where("employee_id = ?", employeeID).
				Count(&count).Error
			return count, err
		},

		"addresses": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("addresses").
				Where("employee_id = ?", employeeID).
				Count(&count).Error
			return count, err
		},

		"identity_documents": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("employee_identity_documents").
				Where("employee_id = ?", employeeID).
				Count(&count).Error
			return count, err
		},

		"employee_documents": func(ctx context.Context) (int64, error) {
			var count int64
			err := r.db.WithContext(ctx).
				Table("employee_documents").
				Where("employee_id = ?", employeeID).
				Count(&count).Error
			return count, err
		},
	}

	var (
		group errgroup.Group
		mu    sync.Mutex
	)

	for section, query := range queries {
		section := section
		query := query

		group.Go(func() error {
			count, err := query(ctx)
			if err != nil {
				return err
			}

			mu.Lock()
			dto.Sections[section] = count > 0
			mu.Unlock()

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return nil, err
	}

	completed := 0

	for _, isComplete := range dto.Sections {
		if isComplete {
			completed++
		}
	}

	// Currently 7 sections are implemented.
	dto.Percentage = completed * 100 / len(queries)

	return dto, nil
}
