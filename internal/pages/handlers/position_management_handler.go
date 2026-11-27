package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PositionHandler struct {
	PositionService services.PositionServiceInterface
}

func NewPositionHandler(positionService services.PositionServiceInterface) *PositionHandler {
	return &PositionHandler{
		PositionService: positionService,
	}
}

func (h *PositionHandler) CreatePosition(c *gin.Context) {
	var req dto.PositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreatePositionHandler - failed to parse request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreatePositionHandler - invalid company ID: %v", err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	result, err := h.PositionService.CreatePosition(
		c.Request.Context(),
		companyID,
		req,
	)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] CreatePositionHandler - failed to create position: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create position",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreatePositionHandler - position created successfully, companyID: %s", companyIDStr)
	c.JSON(http.StatusCreated, result)
}

func (h *PositionHandler) UpdatePosition(c *gin.Context) {
	positionID := c.Param("position_id")

	var req dto.PositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdatePositionHandler - failed to parse request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdatePositionHandler - invalid company ID: %v", err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	result, err := h.PositionService.UpdatePosition(
		c.Request.Context(),
		companyID,
		positionID,
		req,
	)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] UpdatePositionHandler - failed to update position: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to update position",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdatePositionHandler - position updated successfully, companyID: %s", companyIDStr)
	c.JSON(http.StatusOK, result)
}

func (h *PositionHandler) DeletePosition(c *gin.Context) {
	positionID := c.Param("position_id")

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeletePositionHandler - invalid company ID: %v", err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := h.PositionService.DeletePosition(
		c.Request.Context(),
		companyID,
		positionID,
	); err != nil {
		log.Printf("[ERROR] DeletePositionHandler - failed to delete position: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to delete position",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeletePositionHandler - position deleted successfully, companyID: %s", companyIDStr)
	c.Status(http.StatusNoContent)
}

func (h *PositionHandler) DataPositions(c *gin.Context) {
	deptID := c.Query("department_id")

	var departmentID *string
	if deptID != "" {
		departmentID = &deptID
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] DataPositionsHandler - invalid company ID: %v", err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	result, err := h.PositionService.ListPositions(
		c.Request.Context(),
		companyID,
		departmentID,
	)
	if err != nil {
		log.Printf("[ERROR] DataPositionsHandler - failed to list positions: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to list positions",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataPositionsHandler - positions listed successfully, companyID: %s", companyIDStr)
	c.JSON(http.StatusOK, result)
}
