package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type JobVacancyManagementServiceInterface interface {
	CreateJobVacancy(userID, employeeID, companyID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyInfo, error)
	UpdateJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyInfo, error)
	DeleteJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, ipAddress string) error

	DataJobVacancy(ctx context.Context, companyID uuid.UUID) (*dto.DataJobVacancy, error)
	DetailJobVacancy(ctx context.Context, companyID, jobVacancyID uuid.UUID) (*dto.JobVacancyInfo, error)
}

type JobVacancyManagementService struct {
	DB *gorm.DB
}

func NewJobVacancyManagementService(db *gorm.DB) JobVacancyManagementServiceInterface {
	return &JobVacancyManagementService{
		DB: db,
	}
}

func (s *JobVacancyManagementService) CreateJobVacancy(userID, employeeID, companyID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyInfo, error) {

	ctx := context.Background()
	var resp *dto.JobVacancyInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// ============================
		// 1. VALIDASI COMPANY
		// ============================
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// ============================
		// 2. GENERATE PICTURE URL DARI COMPANY
		// ============================
		var pictureURL string
		if company.Picture != "" {
			url, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url: %w", err)
			}
			pictureURL = url
		}

		// ============================
		// 3. PARSE DATE
		// ============================
		publishedAt, closedAt, err := vacancyDates(req.PublishedDate, req.ClosedDate)
		if err != nil {
			return err
		}

		// ============================
		// 4. CONVERT QUALIFICATION TO JSON
		// ============================
		qBytes, err := json.Marshal(req.Qualifications)
		if err != nil {
			return fmt.Errorf("failed to marshal qualifications: %w", err)
		}

		// ============================
		// 5. CREATE JOB VACANCY
		// ============================
		job := models.JobVacancy{
			CompanyProfileID: company.ID,
			CreatedByID:      employeeID,
			Location:         req.Location,
			Position:         req.Position,
			JobType:          req.JobType,
			Description:      req.Description,
			Qualifications:   datatypes.JSON(qBytes),
		}
		job.PublishedDate = publishedAt
		job.ClosedDate = closedAt

		if err := tx.Create(&job).Error; err != nil {
			return fmt.Errorf("failed to create job vacancy: %w", err)
		}

		// ============================
		// 6. LOG
		// ============================
		if err := utils.LogAction(
			tx,
			userID,
			company.ID,
			fmt.Sprintf("created job vacancy: %s", job.Position),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ============================
		// 7. DECODE QUALIFICATION JSON
		// ============================
		var qualificationList []string
		_ = json.Unmarshal(job.Qualifications, &qualificationList)

		// ============================
		// 8. BUILD RESPONSE DTO
		// ============================
		resp = &dto.JobVacancyInfo{
			ID:               job.ID.String(),
			CompanyProfileID: company.ID.String(),
			Picture:          pictureURL,
			CompanyName:      company.Name,
			Location:         job.Location,
			Position:         job.Position,
			JobType:          job.JobType,
			Description:      job.Description,
			Qualification:    qualificationList,
			PublishedDate:    helpers.DateFormat(job.PublishedDate),
			ClosedDate:       helpers.DateFormat(job.ClosedDate),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *JobVacancyManagementService) UpdateJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyInfo, error) {

	ctx := context.Background()
	var resp *dto.JobVacancyInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// ============================
		// 1. GET JOB
		// ============================
		var job models.JobVacancy
		if err := tx.First(&job, "id = ? AND company_profile_id = ?", jobID, companyID).Error; err != nil {
			return fmt.Errorf("job vacancy not found: %w", err)
		}

		// ============================
		// 2. GET COMPANY
		// ============================
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// ============================
		// 3. PARSE TANGGAL JIKA DIKIRIMKAN
		// ============================
		if req.PublishedDate != "" {
			parsed, err := vacancyDate(req.PublishedDate, false)
			if err != nil {
				return err
			}
			job.PublishedDate = parsed
		}

		if req.ClosedDate != "" {
			parsed, err := vacancyDate(req.ClosedDate, true)
			if err != nil {
				return err
			}
			job.ClosedDate = parsed
		}
		if (req.PublishedDate != "" || req.ClosedDate != "") && !job.ClosedDate.After(job.PublishedDate) {
			return invalidInput("closedDate must be after publishedDate")
		}

		// ============================
		// 4. UPDATE DATA STRING BIASA
		// ============================
		if req.Location != "" {
			job.Location = req.Location
		}
		if req.Position != "" {
			job.Position = req.Position
		}
		if req.JobType != "" {
			job.JobType = req.JobType
		}
		if req.Description != "" {
			job.Description = req.Description
		}

		// ============================
		// 5. QUALIFICATIONS (JSON)
		// ============================
		if len(req.Qualifications) > 0 {
			qBytes, err := json.Marshal(req.Qualifications)
			if err != nil {
				return fmt.Errorf("failed to marshal qualifications: %w", err)
			}
			job.Qualifications = datatypes.JSON(qBytes)
		}

		// ============================
		// 6. UPDATE METADATA
		// ============================
		job.UpdatedAt = time.Now()
		job.UpdatedByID = &employeeID

		if err := tx.Save(&job).Error; err != nil {
			return fmt.Errorf("failed to update job vacancy: %w", err)
		}

		// ============================
		// 7. LOG ACTION
		// ============================
		if err := utils.LogAction(
			tx,
			userID,
			company.ID,
			fmt.Sprintf("updated job vacancy: %s", job.Position),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ============================
		// 8. DECODE QUALIFICATIONS
		// ============================
		var qualList []string
		_ = json.Unmarshal(job.Qualifications, &qualList)

		// ============================
		// 9. GENERATE COMPANY PICTURE
		// ============================
		var pictureURL string
		if company.Picture != "" {
			url, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url: %w", err)
			}
			pictureURL = url
		}

		// ============================
		// 10. BUILD RESPONSE
		// ============================
		resp = &dto.JobVacancyInfo{
			ID:               job.ID.String(),
			CompanyProfileID: company.ID.String(),
			Picture:          pictureURL,
			CompanyName:      company.Name,
			Location:         job.Location,
			Position:         job.Position,
			JobType:          job.JobType,
			Description:      job.Description,
			Qualification:    qualList,
			PublishedDate:    helpers.DateFormat(job.PublishedDate),
			ClosedDate:       helpers.DateFormat(job.ClosedDate),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *JobVacancyManagementService) DeleteJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, ipAddress string) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		// ============================
		// 1. CEK DATA JOB
		// ============================
		var job models.JobVacancy
		if err := tx.First(&job, "id = ? AND company_profile_id = ?", jobID, companyID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("job vacancy not found")
			}
			return fmt.Errorf("failed to fetch job vacancy: %w", err)
		}

		// ============================
		// 2. DELETE JOB
		// ============================
		var applicants int64
		if err := tx.Model(&models.Applicant{}).Where("job_vacancy_id = ?", job.ID).Count(&applicants).Error; err != nil {
			return fmt.Errorf("failed to check applicants: %w", err)
		}
		if applicants > 0 {
			if err := tx.Model(&models.JobVacancy{}).Where("id = ?", job.ID).Update("closed_date", time.Now()).Error; err != nil {
				return fmt.Errorf("failed to close job vacancy: %w", err)
			}
		} else if err := tx.Delete(&job).Error; err != nil {
			return fmt.Errorf("failed to delete job vacancy: %w", err)
		}

		// ============================
		// 3. LOG ACTION
		// ============================
		if err := utils.LogAction(
			tx,
			userID,
			companyID,
			fmt.Sprintf("deleted job vacancy: %s", job.Position),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log delete action: %w", err)
		}

		log.Printf("[INFO] Job vacancy deleted successfully: %s", job.Position)
		return nil
	})
}

func (s *JobVacancyManagementService) DataJobVacancy(ctx context.Context, companyID uuid.UUID) (*dto.DataJobVacancy, error) {
	var jobs []models.JobVacancy
	payloads := make([]dto.JobVacancyInfo, 0)

	// Fetch job vacancies
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyID).
		Order("created_at DESC").
		Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch job vacancies: %w", err)
	}

	if len(jobs) == 0 {
		return &dto.DataJobVacancy{
			Count: 0,
			Data:  []dto.JobVacancyInfo{},
		}, nil
	}

	// Kumpulkan semua company_profile_id
	companyIDs := make([]uuid.UUID, 0, len(jobs))
	for _, j := range jobs {
		companyIDs = append(companyIDs, j.CompanyProfileID)
	}

	// Ambil data company profile
	var companies []models.CompanyProfile
	if err := s.DB.WithContext(ctx).
		Where("id IN ?", companyIDs).
		Find(&companies).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch company profiles: %w", err)
	}

	// Jadikan map agar lookup cepat
	companyMap := make(map[uuid.UUID]models.CompanyProfile, len(companies))
	for _, c := range companies {
		companyMap[c.ID] = c
	}

	for _, job := range jobs {
		company := companyMap[job.CompanyProfileID]

		// Generate presigned URL untuk company picture (ambil dari CompanyProfile)
		var pictureURL string
		if company.Picture != "" {
			if url, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour); err == nil {
				pictureURL = url
			}
		}

		// Decode Qualifications (datatypes.JSON) -> []string
		var qualList []string
		if len(job.Qualifications) > 0 {
			if err := json.Unmarshal(job.Qualifications, &qualList); err != nil {
				// jika gagal decode, jangan gagal total — logika fallback: kosongkan list
				qualList = []string{}
			}
		} else {
			qualList = []string{}
		}
		qualList = helpers.NormalizeStringSlice(qualList)

		payload := dto.JobVacancyInfo{
			ID:               job.ID.String(),
			CompanyProfileID: job.CompanyProfileID.String(),
			Picture:          pictureURL,
			CompanyName:      company.Name, // pastikan field di CompanyProfile bernama Name
			Location:         job.Location,
			Position:         job.Position,
			JobType:          job.JobType,
			Description:      job.Description,
			Qualification:    qualList,
			PublishedDate:    helpers.DateFormat(job.PublishedDate),
			ClosedDate:       helpers.DateFormat(job.ClosedDate),
		}

		payloads = append(payloads, payload)
	}

	return &dto.DataJobVacancy{
		Count: len(payloads),
		Data:  payloads,
	}, nil
}

func (s *JobVacancyManagementService) DetailJobVacancy(
	ctx context.Context,
	companyID, jobVacancyID uuid.UUID,
) (*dto.JobVacancyInfo, error) {

	var job models.JobVacancy

	// Preload company profile agar companyName dan picture tersedia
	if err := s.DB.WithContext(ctx).
		Preload("CompanyProfile").
		Where("id = ? AND company_profile_id = ?", jobVacancyID, companyID).
		First(&job).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("job vacancy not found")
		}
		return nil, fmt.Errorf("failed to fetch job vacancy: %w", err)
	}

	// --- Generate picture dari CompanyProfile ---
	var pictureURL string
	if job.CompanyProfile.Picture != "" {
		if url, err := utils.GeneratePresignedURL(ctx, job.CompanyProfile.Picture, 24*time.Hour); err == nil {
			pictureURL = url
		}
	}

	// --- Decode qualifications JSON ---
	var qualList []string
	if len(job.Qualifications) > 0 {
		if err := json.Unmarshal(job.Qualifications, &qualList); err != nil {
			qualList = []string{}
		}
	}
	qualList = helpers.NormalizeStringSlice(qualList)

	// --- Build response ---
	payload := &dto.JobVacancyInfo{
		ID:               job.ID.String(),
		CompanyProfileID: job.CompanyProfileID.String(),
		Picture:          pictureURL,
		CompanyName:      job.CompanyProfile.Name,
		Location:         job.Location,
		Position:         job.Position,
		JobType:          job.JobType,
		Description:      job.Description,
		Qualification:    qualList,
		PublishedDate:    helpers.DateFormat(job.PublishedDate),
		ClosedDate:       helpers.DateFormat(job.ClosedDate),
	}

	return payload, nil
}
