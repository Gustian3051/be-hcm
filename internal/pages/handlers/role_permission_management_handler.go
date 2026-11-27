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

type RoleAndPermissionHandler struct {
	RoleAndPermissionService services.RolePermissionServiceInterface
}

func NewRoleAndPermissionHandler(roleAndPermissionService services.RolePermissionServiceInterface) *RoleAndPermissionHandler {
	return &RoleAndPermissionHandler{
		RoleAndPermissionService: roleAndPermissionService,
	}
}

// CreateRoleAndPermissionHandler godoc
// @ID CreateRoleAndPermissionHandler
// @Security BearerToken
// @Summary Create a new role with permissions
// @Description Create a role and assign permissions for the authenticated user's company.
// @Tags Role-And-Permission
// @Accept json
// @Produce json
// @Param body body dto.RolePermissionRequest true "Role with permissions payload"
// @Success 200 {object} dto.RolePermissionPayload "Role created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or failed to create role"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/create [post]
func (h *RoleAndPermissionHandler) CreateRoleAndPermissionHandler(c *gin.Context) {
	var req dto.RolePermissionRequest

	companyIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateRoleAndPermissionHandler - invalid payload, userID: %s, companyID: %s, reason: %v", userIDStr, companyIDStr, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.RoleAndPermissionService.CreateRoleWithPermission(userID, companyID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateRoleAndPermissionHandler - failed to create role: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create role",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateRoleAndPermissionHandler - role created successfully, userID: %s, companyID: %s, RoleName: %s",
		userID, companyID, req.Name)

	c.JSON(http.StatusOK, resp)
}

// UpdateRoleAndPermissionHandler godoc
// @ID UpdateRoleAndPermissionHandler
// @Security BearerToken
// @Summary Update an existing role with permissions
// @Description Update role details and permissions for a specific role ID within the authenticated user's company.
// @Tags Role-And-Permission
// @Accept json
// @Produce json
// @Param role_id path string true "Role ID (UUID)"
// @Param body body dto.RolePermissionRequest true "Role update payload"
// @Success 200 {object} dto.RolePermissionPayload "Role updated successfully"
// @Failure 400 {object} dto.Error "Invalid role ID or request payload"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/update/{role_id} [put]
func (h *RoleAndPermissionHandler) UpdateRoleAndPermissionHandler(c *gin.Context) {
	var req dto.RolePermissionRequest
	param := c.Param("role_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	roleID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] UpdateRoleAndPermissionHandler - invalid role ID: %s, reason: %v", param, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid role ID",
			Detail:  publicDetail(err),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateRoleAndPermissionHandler - invalid user ID: %s, reason: %v", userIDStr, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateRoleAndPermissionHandler - invalid company ID: %s, reason: %v", companyIDStr, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateRoleAndPermissionHandler - invalid request payload, user ID: %s, company ID: %s, reason: %v", userID, companyID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.RoleAndPermissionService.UpdateRoleWithPermission(userID, companyID, roleID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateRoleAndPermissionHandler - failed to update role: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create role",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateRoleAndPermissionHandler - role updated successfully, user ID: %s,  company ID: %s, role ID: %s", userID, companyID, roleID)
	c.JSON(http.StatusOK, resp)
}

// DeleteRoleAndPermissionHandler godoc
// @ID DeleteRoleAndPermissionHandler
// @Security BearerToken
// @Summary Delete a role with permissions
// @Description Delete a role and its associated permissions by role ID within the authenticated user's company.
// @Tags Role-And-Permission
// @Param role_id path string true "Role ID (UUID)"
// @Success 200 {object} dto.Success "Role deleted successfully"
// @Failure 400 {object} dto.Error "Invalid role ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/delete/{role_id} [delete]
func (h *RoleAndPermissionHandler) DeleteRoleAndPermissionHandler(c *gin.Context) {
	param := c.Param("role_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteRoleAndPermissionHandler - invalid user ID: %s, reason: %v", userIDStr, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteRoleAndPermissionHandler - invalid company ID: %s, reason: %v", companyIDStr, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	roleID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteRoleAndPermissionHandler - invalid role ID: %s, reason: %v", param, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid role ID",
			Detail:  publicDetail(err),
		})
		return
	}

	err = h.RoleAndPermissionService.DeleteRoleWithPermission(userID, companyID, roleID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] DeleteRoleAndPermissionHandler - failed to delete role: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete role",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeleteRoleAndPermissionHandler - role deleted successfully, user ID: %s, company ID: %s, role ID: %s", userID, companyID, roleID)
	c.JSON(http.StatusOK, dto.Success{
		Message: "Role deleted successfully",
	})
}

// DetailRoleAndPermissionHandler godoc
// @ID DetailRoleAndPermissionHandler
// @Security BearerToken
// @Summary Get details of a role with permissions
// @Description Retrieve a role and its permissions by role ID within the authenticated user's company.
// @Tags Role-And-Permission
// @Param role_id path string true "Role ID (UUID)"
// @Success 200 {object} dto.RolePermissionPayload "Role details retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid role ID"
// @Failure 404 {object} dto.Error "Role not found"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/detail/{role_id} [get]
func (h *RoleAndPermissionHandler) DetailRoleAndPermissionHandler(c *gin.Context) {
	ctx := c.Request.Context()
	param := c.Param("role_id")

	companyIDStr := middleware.GetCompanyProfileID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailRoleAndPermissionHandler - invalid company ID: %s, reason: %v", companyIDStr, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	roleID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DetailRoleAndPermissionHandler - invalid role ID: %s, reason: %v", param, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid role ID",
			Detail:  publicDetail(err),
		})
		return
	}

	result, err := h.RoleAndPermissionService.DetailRoleAndPermission(ctx, companyID, roleID)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "role not found" {
			status = http.StatusNotFound
		}

		log.Printf("[ERROR] DetailRoleAndPermissionHandler - failed to get role and permissions, company ID: %s, role ID: %s, reason: %v", companyID, roleID, err)
		c.JSON(status, dto.Error{
			Message: "failed to get role and permissions",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DetailRoleAndPermissionHandler - role and permissions retrieved successfully, company ID: %s, role ID: %s", companyID, roleID)
	c.JSON(http.StatusOK, result)
}

// DataRoleAndPermissionHandler godoc
// @ID DataRoleAndPermissionHandler
// @Security BearerToken
// @Summary List all roles with permissions
// @Description Retrieve all roles and their permissions for the authenticated user's company.
// @Tags Role-And-Permission
// @Success 200 {object} dto.DataRoleAndPermission "Roles retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/data [get]
func (h *RoleAndPermissionHandler) DataRoleAndPermissionHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataRoleAndPermissionHandler - invalid company ID: %s, reason: %v", companyIDStr, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.RoleAndPermissionService.DataRoleAndPermission(ctx, companyID)
	if err != nil {
		log.Printf("[ERROR] DataRoleAndPermissionHandler - failed to fetch roles, company ID: %s, reason: %v", companyID, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch roles and permissions",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataRoleAndPermissionHandler - roles fetched successfully, company ID: %s", companyID)
	c.JSON(http.StatusOK, dto.DataRoleAndPermission{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DataPermissionsHandler godoc
// @ID DataPermissionsHandler
// @Security BearerToken
// @Summary List all permissions grouped
// @Description Retrieve all permissions grouped by category for the authenticated user's company.
// @Tags Role-And-Permission
// @Success 200 {object} dto.ResponsePermissionGroup "Permissions grouped successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/role-permission/data/permission [get]
func (h *RoleAndPermissionHandler) DataPermissionsHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataPermissionsHandler - invalid companyID: %s, reason: %v", companyID, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.RoleAndPermissionService.DataPermission(c, companyID)
	if err != nil {
		log.Printf("[ERROR] DataPermissionsHandler - failed to group permissions, reason: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to group permissions",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataPermissionsHandler - grouped permissions successfully")
	c.JSON(http.StatusOK, dto.ResponsePermissionGroup{
		Message: "Permissions grouped successfully",
		Data:    resp,
	})
}
