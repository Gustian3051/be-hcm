package handlers

import (
	"context"
	"net/http"
	"testing"

	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type rejectingShifts struct{ services.ShiftServiceInterface }

func (rejectingShifts) CreateShift(context.Context, uuid.UUID, uuid.UUID, dto.ShiftRequest, string) (*dto.ShiftInfo, error) {
	return nil, services.ErrInvalidInput
}

type rejectingPositions struct {
	services.PositionServiceInterface
}

func (rejectingPositions) CreatePosition(context.Context, uuid.UUID, dto.PositionRequest) (*dto.PositionInfo, error) {
	return nil, services.ErrInvalidInput
}

func TestInvalidInputIsBadRequest(t *testing.T) {
	withIDs := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.CtxEmployeeIDKey, uuid.NewString())
			handler(c)
		}
	}
	shift := `{"shiftName":"s","workDayIds":["` + uuid.NewString() + `"],"dateStart":"2027-03-01","dateEnd":"2027-03-02","shiftStartTime":"08:00","shiftEndTime":"17:00"}`

	if got := perform(withIDs(NewShiftHandler(rejectingShifts{}).CreateShiftHandler), "/s", "/s", shift); got != http.StatusBadRequest {
		t.Errorf("shift: status = %d, want 400", got)
	}
	if got := perform(withIDs(NewPositionHandler(rejectingPositions{}).CreatePosition), "/p", "/p", `{}`); got != http.StatusBadRequest {
		t.Errorf("position: status = %d, want 400", got)
	}
}
