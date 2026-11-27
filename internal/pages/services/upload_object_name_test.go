package services

import (
	"context"
	"path"
	"slices"
	"testing"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/google/uuid"
)

func assertDistinctKeys(t *testing.T, keys []string, want int) {
	t.Helper()
	if len(keys) != want {
		t.Fatalf("uploads = %v, want %d", keys, want)
	}
	unique := slices.Compact(slices.Sorted(slices.Values(keys)))
	if len(unique) != want {
		t.Fatalf("uploads overwrite each other: %v", keys)
	}
}

func TestApplicantUploadsUseUniqueObjectNames(t *testing.T) {
	storage := useFakeStorage(t)
	db := newTestDB(t)
	createModelTables(t, db, &models.JobVacancy{})
	companyID, jobID := uuid.New(), uuid.New()
	must(t, db.Create(&models.JobVacancy{ID: jobID, CompanyProfileID: companyID, Qualifications: []byte("[]"),
		PublishedDate: time.Now().Add(-time.Hour), ClosedDate: time.Now().Add(time.Hour)}).Error)
	service := NewApplicantService(db)

	for range 2 {
		// No applicants table: the call fails after both files are uploaded.
		_, _ = service.CreateApplicant(&dto.ApplicantRequest{
			BirthDate:       "2000-01-01",
			CVFile:          testFile(t, "cv.PDF"),
			CertificateFile: testFile(t, "cert.pdf"),
		}, jobID, companyID, "127.0.0.1")
	}

	assertDistinctKeys(t, storage.puts, 4)
	for _, key := range storage.puts {
		if path.Ext(key) != ".pdf" {
			t.Fatalf("key %q should keep a lowercase extension", key)
		}
	}
}

func TestCompanyDocumentUploadsUseUniqueObjectNames(t *testing.T) {
	storage := useFakeStorage(t)
	companyID := uuid.New()
	db := newTestDB(t, "CREATE TABLE company_profiles (id text, name text)")
	if err := db.Exec("INSERT INTO company_profiles (id, name) VALUES (?, 'Acme')", companyID.String()).Error; err != nil {
		t.Fatalf("insert company: %v", err)
	}
	service := NewCompanyProfileService(db, nil)

	for range 2 {
		// No files table: the call fails after the file is uploaded.
		_, _ = service.UploadCompanyDocument(context.Background(), uuid.New(), companyID,
			&dto.FileDocument{FileName: "doc", File: testFile(t, "doc.pdf")}, "127.0.0.1")
	}

	assertDistinctKeys(t, storage.puts, 2)
	for _, key := range storage.puts {
		// Old data stores an object at company_documents/<id>, and MinIO cannot
		// nest keys under an existing object.
		if path.Dir(key) == "company_documents/"+companyID.String() {
			t.Fatalf("key %q is nested under a legacy object", key)
		}
	}
}

func TestDeleteCompanyDocumentKeepsObjectSharedByOtherRows(t *testing.T) {
	storage := useFakeStorage(t)
	companyID, first, second := uuid.New(), uuid.New(), uuid.New()
	db := newTestDB(t,
		"CREATE TABLE company_profiles (id text, name text)",
		"CREATE TABLE files (id text, company_profile_id text, file_name text, file_path text, created_at datetime, updated_at datetime)",
		"CREATE TABLE employees (id text, user_id text, full_name text)",
		"CREATE TABLE log_actions (id text, user_id text, company_profile_id text, action text, ip_address text, date_time datetime)",
	)
	shared := "company_documents/" + companyID.String()
	db.Exec("INSERT INTO company_profiles (id, name) VALUES (?, 'Acme')", companyID.String())
	for _, id := range []uuid.UUID{first, second} {
		db.Exec("INSERT INTO files (id, company_profile_id, file_name, file_path) VALUES (?, ?, 'doc', ?)",
			id.String(), companyID.String(), shared)
	}
	service := NewCompanyProfileService(db, nil)

	if _, err := service.DeleteCompanyDocument(context.Background(), uuid.New(), companyID, first, "127.0.0.1"); err != nil {
		t.Fatalf("delete first: %v", err)
	}
	if len(storage.deletes) != 0 {
		t.Fatalf("removed object still used by another document: %v", storage.deletes)
	}

	if _, err := service.DeleteCompanyDocument(context.Background(), uuid.New(), companyID, second, "127.0.0.1"); err != nil {
		t.Fatalf("delete second: %v", err)
	}
	if !slices.Equal(storage.deletes, []string{shared}) {
		t.Fatalf("deletes = %v, want [%s]", storage.deletes, shared)
	}
}
