package services

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"humadify/config"
	"humadify/database"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

type CompanyProfileServiceInterface interface {
	GetCompanyForUser(ctx context.Context, user *models.User) (dto.CompanyInfo, error)

	GeneralInformation(ctx context.Context, userID, companyID uuid.UUID, req *dto.GeneralInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	CompanyInformation(ctx context.Context, userID, companyID uuid.UUID, req *dto.CompanyInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	OwnerInformation(ctx context.Context, userID, companyID uuid.UUID, req *dto.OwnerInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	UploadCompanyDocument(ctx context.Context, userID, companyID uuid.UUID, req *dto.FileDocument, ipAddress string) (*dto.CompanyProfileResponse, error)
	DeleteCompanyDocument(ctx context.Context, userID, companyID, fileID uuid.UUID, ipAddress string) (*dto.CompanyProfileResponse, error)

	DataFilesCompany(ctx context.Context, userID, companyID uuid.UUID) ([]dto.FileDocumentData, error)
	DataCompanyProfile(ctx context.Context, companyID uuid.UUID) (*dto.CompanyProfileResponse, error)
}

type CompanyProfileService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewCompanyProfileService(db *gorm.DB, cfg *config.Config) CompanyProfileServiceInterface {
	return &CompanyProfileService{
		DB:  db,
		Cfg: cfg,
	}
}

func (s *CompanyProfileService) GetCompanyForUser(ctx context.Context, user *models.User) (dto.CompanyInfo, error) {
	var ci dto.CompanyInfo

	if user == nil || user.CompanyProfileID == nil {
		return ci, nil
	}

	var company models.CompanyProfile
	if err := s.DB.WithContext(ctx).
		Preload("CompanyPackageHistory", "is_active = ?", true).
		Preload("CompanyPackageHistory.Package").
		Where("id = ?", *user.CompanyProfileID).
		First(&company).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ci, nil
		}
		return ci, fmt.Errorf("gagal mengambil data perusahaan: %w", err)
	}

	var startDate, endDate string
	var packageName string

	var activePackage *models.CompanyPackageHistory
	for i := range company.CompanyPackageHistory {
		if company.CompanyPackageHistory[i].IsActive {
			activePackage = &company.CompanyPackageHistory[i]
			break
		}
	}
	if activePackage != nil {
		startDate = helpers.DateFormat(activePackage.StartDate)
		if activePackage.EndDate != nil {
			endDate = helpers.DateFormat(*activePackage.EndDate)
		}
		if activePackage.Package != nil {
			packageName = activePackage.Package.Name
		}
	}

	ci = dto.CompanyInfo{
		ID:            company.ID.String(),
		CompanyName:   company.Name,
		EmployeeCount: company.EmployeeCount,
		IsActive:      activePackage != nil && activePackage.IsActive,
		IsTrial:       activePackage != nil && activePackage.IsTrial,
		StartDate:     startDate,
		EndDate:       endDate,
		PackageName:   packageName,
	}

	return ci, nil
}

func (s *CompanyProfileService) GeneralInformation(ctx context.Context, userID uuid.UUID, companyID uuid.UUID, req *dto.GeneralInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {

	req.Name = strings.TrimSpace(req.Name)
	// Replaced files are removed after the commit, new ones if it fails.
	var replaced, uploaded []string

	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var taken int64
		if err := tx.Model(&models.CompanyProfile{}).Where("LOWER(name) = LOWER(?) AND id <> ?", req.Name, company.ID).Count(&taken).Error; err != nil {
			return fmt.Errorf("check company name: %w", err)
		}
		if taken > 0 {
			return utils.ErrCompanyNameTaken
		}
		company.Name = req.Name
		company.BussinessType = req.BussinessType

		if req.CoverPicture != nil && req.CoverPicture.Size > 0 {

			objectPath := fmt.Sprintf(
				"company/%s/cover/%s%s",
				company.ID.String(),
				uuid.NewString(),
				filepath.Ext(req.CoverPicture.Filename),
			)

			uploadRes, err := utils.UploadFileToMinio(
				ctx,
				req.CoverPicture,
				objectPath,
			)
			if err != nil {
				return fmt.Errorf("failed upload cover picture: %w", err)
			}

			replaced = append(replaced, company.CoverPicture)
			uploaded = append(uploaded, uploadRes.ObjectName)

			company.CoverPicture = uploadRes.ObjectName
		}

		if req.Picture != nil && req.Picture.Size > 0 {

			objectPath := fmt.Sprintf(
				"company/%s/picture/%s%s",
				company.ID.String(),
				uuid.NewString(),
				filepath.Ext(req.Picture.Filename),
			)

			uploadRes, err := utils.UploadFileToMinio(
				ctx,
				req.Picture,
				objectPath,
			)
			if err != nil {
				return fmt.Errorf("failed upload picture: %w", err)
			}

			replaced = append(replaced, company.Picture)
			uploaded = append(uploaded, uploadRes.ObjectName)

			company.Picture = uploadRes.ObjectName
		}

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update general information: %w", err)
		}

		if err := utils.LogAction(
			tx,
			userID,
			company.ID,
			"update general information",
			ipAddress,
		); err != nil {
			return err
		}

		var pkgHistory models.CompanyPackageHistory
		_ = tx.
			Where("company_profile_id = ? AND is_active = ?", company.ID, true).
			Order("created_at DESC").
			Preload("Package").
			First(&pkgHistory).Error

		var coverURL, pictureURL string

		if company.CoverPicture != "" {
			coverURL, _ = utils.GeneratePresignedURL(
				ctx,
				company.CoverPicture,
				15*time.Minute,
			)
		}

		if company.Picture != "" {
			pictureURL, _ = utils.GeneratePresignedURL(
				ctx,
				company.Picture,
				15*time.Minute,
			)
		}

		resp = &dto.CompanyProfileResponse{
			ID:            company.ID.String(),
			IDCompany:     helpers.SafeStringPtr(company.IDCompany),
			Name:          company.Name,
			BussinessType: company.BussinessType,
			EmployeeCount: company.EmployeeCount,
			PackageName: func() string {
				if pkgHistory.Package != nil {
					return pkgHistory.Package.Name
				}
				return ""
			}(),
			JoinedDate:   company.CreatedAt.Format(time.RFC3339),
			IsActive:     pkgHistory.IsActive,
			CoverPicture: coverURL,
			Picture:      pictureURL,
		}

		return nil
	})

	if err != nil {
		removeUploads(ctx, uploaded...)
		return nil, err
	}
	removeUploads(ctx, replaced...)

	return resp, nil
}

func (s *CompanyProfileService) CompanyInformation(ctx context.Context, userID, companyID uuid.UUID, req *dto.CompanyInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {

	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.Preload("Files").
			First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// ===== Update Company Information (DTO Driven) =====
		email := req.CompanyEmail
		if email != "" {
			company.EmailAddress = &email
		}
		telephone := req.CompanyTelephone
		if telephone != "" {
			company.PhoneNumberCompany = &telephone
		}
		website := req.Website
		if website != "" {
			company.Website = &website
		}
		npwp := req.NPWP
		if npwp != "" {
			company.NPWP = &npwp
		}
		regionCode := req.RegionCode
		if regionCode != "" {
			company.RegionCode = &regionCode
		}
		address := req.Address
		if address != "" {
			company.Address = &address
		}
		instagram := req.Instagram
		if instagram != "" {
			company.Instagram = &instagram
		}
		facebook := req.Facebook
		if facebook != "" {
			company.Facebook = &facebook
		}
		youtube := req.Youtube
		if youtube != "" {
			company.Youtube = &youtube
		}
		company.UpdatedAt = time.Now()

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update company information: %w", err)
		}

		// ===== Log Action =====
		if err := utils.LogAction(
			tx,
			userID,
			company.ID,
			"update company information",
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ===== Build Response =====
		resp = &dto.CompanyProfileResponse{
			ID:         company.ID.String(),
			IDCompany:  helpers.SafeStringPtr(company.IDCompany),
			Name:       company.Name,
			Email:      helpers.SafeStringPtr(company.EmailAddress),
			Telephone:  helpers.SafeStringPtr(company.PhoneNumberCompany),
			Website:    helpers.SafeStringPtr(company.Website),
			NPWP:       helpers.SafeStringPtr(company.NPWP),
			RegionCode: helpers.SafeStringPtr(company.RegionCode),
			Address:    helpers.SafeStringPtr(company.Address),
			Instagram:  helpers.SafeStringPtr(company.Instagram),
			Facebook:   helpers.SafeStringPtr(company.Facebook),
			Youtube:    helpers.SafeStringPtr(company.Youtube),
			File:       nil,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) OwnerInformation(ctx context.Context, userID, companyID uuid.UUID, req *dto.OwnerInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {
	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		if req.OwnerName != nil {
			company.OwnerName = req.OwnerName
		}
		if req.OwnerPosition != nil {
			company.OwnerPosition = req.OwnerPosition
		}
		if req.OwnerEmail != nil {
			company.OwnerEmail = req.OwnerEmail
		}
		if req.OwnerPhoneNumber != nil {
			company.OwnerPhoneNumber = req.OwnerPhoneNumber
		}

		company.UpdatedAt = time.Now()

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update owner information: %w", err)
		}

		if err := utils.LogAction(tx, userID, company.ID, "updated owner information", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.CompanyProfileResponse{
			ID:               company.ID.String(),
			Name:             company.Name,
			OwnerName:        helpers.SafeStringPtr(company.OwnerName),
			OwnerPosition:    helpers.SafeStringPtr(company.OwnerPosition),
			OwnerEmail:       helpers.SafeStringPtr(company.OwnerEmail),
			OwnerPhoneNumber: helpers.SafeStringPtr(company.OwnerPhoneNumber),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DataFilesCompany(ctx context.Context, userID, companyID uuid.UUID) ([]dto.FileDocumentData, error) {
	var fileData []dto.FileDocumentData

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// Pastikan perusahaan ada
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get company files: %w", err)
		}

		fileData = make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return fileData, nil
}

func (s *CompanyProfileService) UploadCompanyDocument(ctx context.Context, userID, companyID uuid.UUID, req *dto.FileDocument, ipAddress string) (*dto.CompanyProfileResponse, error) {

	var resp *dto.CompanyProfileResponse

	var uploaded string
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		if req.File == nil {
			return fmt.Errorf("no file provided")
		}

		// Not "company_documents/": legacy objects there block nested keys in MinIO.
		objectName := utils.UniqueObjectName(fmt.Sprintf("company-documents/%s", companyID), req.File.Filename)
		uploadResult, err := utils.UploadFileToMinio(ctx, req.File, objectName)
		if err != nil {
			return fmt.Errorf("failed to upload to MinIO: %w", err)
		}

		uploaded = uploadResult.ObjectName

		newFile := models.File{
			CompanyProfileID: company.ID,
			FileName:         req.FileName,
			FilePath:         uploadResult.ObjectName,
		}
		if err := tx.Create(&newFile).Error; err != nil {
			return fmt.Errorf("failed to save file metadata: %w", err)
		}

		if err := utils.LogAction(tx, userID, company.ID, fmt.Sprintf("uploaded document: %s", req.FileName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get company files: %w", err)
		}

		fileData := make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		resp = &dto.CompanyProfileResponse{
			ID:   company.ID.String(),
			Name: company.Name,
			File: fileData,
		}

		return nil
	})

	if err != nil {
		removeUploads(ctx, uploaded)
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DeleteCompanyDocument(ctx context.Context, userID, companyID, fileID uuid.UUID, ipAddress string) (*dto.CompanyProfileResponse, error) {

	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var file models.File
		if err := tx.First(&file, "id = ? AND company_profile_id = ?", fileID, company.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("file not found")
			}
			return fmt.Errorf("failed to find file: %w", err)
		}

		// Older uploads share one object per company; keep it while still referenced.
		var sharing int64
		if err := tx.Model(&models.File{}).
			Where("file_path = ? AND id <> ?", file.FilePath, file.ID).
			Count(&sharing).Error; err != nil {
			return fmt.Errorf("failed to check file references: %w", err)
		}
		if sharing == 0 {
			if err := database.MinioClient.RemoveObject(ctx, config.Cfg.MinioBucket, file.FilePath, minio.RemoveObjectOptions{}); err != nil {
				return fmt.Errorf("failed to delete file from MinIO: %w", err)
			}
		}

		if err := tx.Delete(&file).Error; err != nil {
			return fmt.Errorf("failed to delete file metadata: %w", err)
		}

		if err := utils.LogAction(tx, userID, company.ID, fmt.Sprintf("deleted document: %s", file.FileName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get remaining files: %w", err)
		}

		fileData := make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		resp = &dto.CompanyProfileResponse{
			ID:   company.ID.String(),
			Name: company.Name,
			File: fileData,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DataCompanyProfile(ctx context.Context, companyID uuid.UUID) (*dto.CompanyProfileResponse, error) {

	var company models.CompanyProfile
	if err := s.DB.
		Preload("CurrentPackage").
		Preload("CompanyPackageHistory", "is_active = ?", true).
		Preload("Files").
		First(&company, "id = ?", companyID).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("company not found")
		}
		return nil, fmt.Errorf("failed to get company profile: %w", err)
	}

	// ===== Employee Count =====
	var employeeCount int64
	if err := s.DB.Model(&models.Employee{}).
		Where("company_profile_id = ?", companyID).
		Count(&employeeCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count employees: %w", err)
	}

	// ===== Active Package =====
	var activePackage *models.CompanyPackageHistory
	if len(company.CompanyPackageHistory) > 0 {
		activePackage = &company.CompanyPackageHistory[0]
	}

	// ===== Generate Company Images URL =====
	var coverURL, pictureURL string

	if company.CoverPicture != "" {
		if url, err := utils.GeneratePresignedURL(ctx, company.CoverPicture, 24*time.Hour); err == nil {
			coverURL = url
		}
	}

	if company.Picture != "" {
		if url, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour); err == nil {
			pictureURL = url
		}
	}

	// ===== File Documents =====
	fileData := make([]dto.FileDocumentData, 0, len(company.Files))
	for _, f := range company.Files {
		url, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("failed to generate file url (%s): %w", f.FileName, err)
		}

		fileData = append(fileData, dto.FileDocumentData{
			ID:       f.ID.String(),
			FileName: f.FileName,
			File:     url,
		})
	}

	// ===== Build Response (DTO Contract) =====
	resp := &dto.CompanyProfileResponse{
		ID:            company.ID.String(),
		IDCompany:     helpers.DerefString(company.IDCompany),
		Name:          company.Name,
		BussinessType: company.BussinessType,
		EmployeeCount: int(employeeCount),
		CoverPicture:  coverURL,
		Picture:       pictureURL,
		PackageName: func() string {
			if company.CurrentPackage != nil {
				return company.CurrentPackage.Name
			}
			return ""
		}(),
		JoinedDate: company.CreatedAt.Format(time.RFC3339),
		IsActive:   activePackage != nil && activePackage.IsActive,

		// Company Information
		Email:      helpers.DerefString(company.EmailAddress),
		Telephone:  helpers.DerefString(company.PhoneNumberCompany),
		Website:    helpers.DerefString(company.Website),
		NPWP:       helpers.DerefString(company.NPWP),
		RegionCode: helpers.DerefString(company.RegionCode),
		Address:    helpers.DerefString(company.Address),
		Instagram:  helpers.DerefString(company.Instagram),
		Facebook:   helpers.DerefString(company.Facebook),
		Youtube:    helpers.DerefString(company.Youtube),

		// Owner Information
		OwnerName:        helpers.DerefString(company.OwnerName),
		OwnerPosition:    helpers.DerefString(company.OwnerPosition),
		OwnerEmail:       helpers.DerefString(company.OwnerEmail),
		OwnerPhoneNumber: helpers.DerefString(company.OwnerPhoneNumber),

		// File Document
		File: fileData,
	}

	return resp, nil
}
