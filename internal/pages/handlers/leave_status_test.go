package handlers

import (
	"context"
	"net/http"
	"testing"

	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingLeaveDecisions struct {
	services.WorkLeaveManagementServiceInterface
	err error
}

func (s failingLeaveDecisions) ApproveWorkLeave(uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, dto.ApproveWorkLeaveRequest, string) (*dto.WorkLeavePayload, error) {
	return nil, s.err
}

type failingLeaveRequests struct {
	services.WorkLeaveServiceInterface
}

func (failingLeaveRequests) CreateWorkLeave(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, dto.CreateWorkLeaveRequest, string) (*dto.WorkLeavePayload, error) {
	return nil, services.ErrLeaveOverlap
}

type failingCompanyUploads struct {
	services.CompanyProfileServiceInterface
}

func (failingCompanyUploads) UploadCompanyDocument(context.Context, uuid.UUID, uuid.UUID, *dto.FileDocument, string) (*dto.CompanyProfileResponse, error) {
	return nil, utils.ErrInvalidUpload
}

func TestLeaveAndUploadErrorStatusCodes(t *testing.T) {
	employeeID := uuid.New()
	withEmployee := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.CtxEmployeeIDKey, employeeID.String())
			handler(c)
		}
	}
	id := uuid.NewString()

	decisions := NewWorkLeaveManagementHandler(failingLeaveDecisions{err: services.ErrLeaveNotPending})
	got := perform(withEmployee(decisions.ApproveOrRejectWorkLeaveHandler), "/a/:work_leave_id", "/a/"+id, `{"status":"approved"}`)
	if got != http.StatusConflict {
		t.Errorf("processed leave: status = %d, want 409", got)
	}

	requests := NewWorkLeaveHandler(failingLeaveRequests{})
	body := `{"leaveType":"annual","reason":"r","startDate":"2027-03-01T00:00:00Z","endDate":"2027-03-02T00:00:00Z"}`
	got = perform(withEmployee(requests.CreateWorkLeaveHandler), "/c/:employee_id", "/c/"+employeeID.String(), body)
	if got != http.StatusConflict {
		t.Errorf("overlapping leave: status = %d, want 409", got)
	}

	company := NewCompanyProfileHandler(failingCompanyUploads{})
	got = performMultipart(t, company.UploadCompanyDocumentHandler, map[string]string{"fileName": "doc"}, "file")
	if got != http.StatusBadRequest {
		t.Errorf("invalid document: status = %d, want 400", got)
	}
}
