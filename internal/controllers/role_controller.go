package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"
)

// RoleController gère les opérations sur les rôles
type RoleController struct {
	db *gorm.DB
}

// NewRoleController crée un nouveau controller de rôles
func NewRoleController(db *gorm.DB) *RoleController {
	return &RoleController{
		db: db,
	}
}

// GetAll godoc
// @Summary      Liste des rôles
// @Description  Récupère tous les rôles disponibles avec pagination
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "Numéro de page" default(1)
// @Param        page_size query int false "Taille de page" default(20)
// @Param        search query string false "Recherche par nom/code"
// @Param        include_permissions query bool false "Inclure les permissions" default(false)
// @Success      200 {object} utils.PaginatedResponse
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      500 {object} models.ErrorResponseDTO
// @Router       /admin/roles [get]
func (rc *RoleController) GetAll(c *gin.Context) {
	// Pagination
	var pagination models.PaginationQueryDTO
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "invalid pagination parameters",
			Code:  "INVALID_PARAMS",
		})
		return
	}

	includePermissions := c.Query("include_permissions") == "true"

	// Query de base
	query := rc.db.Model(&models.Role{})

	// Recherche
	if pagination.Search != "" {
		search := "%" + pagination.Search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", search, search)
	}

	// Count total
	var total int64
	query.Count(&total)

	// Pagination
	offset := (pagination.Page - 1) * pagination.PageSize
	query = query.Offset(offset).Limit(pagination.PageSize)

	// Sort
	if pagination.SortDesc {
		query = query.Order(pagination.SortBy + " DESC")
	} else {
		query = query.Order(pagination.SortBy + " ASC")
	}

	// Récupérer les rôles
	var roles []models.Role
	if includePermissions {
		query = query.Preload("Permissions")
	}

	if err := query.Find(&roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch roles",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Convertir en DTO
	roleDTOs := make([]*models.RoleListDTO, len(roles))
	for i, role := range roles {
		permCount := 0
		if includePermissions {
			permCount = len(role.Permissions)
		} else {
			// Compter les permissions
			rc.db.Model(&role).Association("Permissions").Count()
			permCount = int(rc.db.Model(&role).Association("Permissions").Count())
		}
		roleDTOs[i] = models.ToRoleListDTO(&role, permCount)
	}

	// Réponse paginée
	response := utils.NewPaginatedResponse(roleDTOs, pagination.Page, pagination.PageSize, total)
	c.JSON(http.StatusOK, response)
}

// GetByID godoc
// @Summary      Détails d'un rôle
// @Description  Récupère les détails d'un rôle avec ses permissions
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Role ID"
// @Success      200 {object} models.RoleResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/roles/{id} [get]
func (rc *RoleController) GetByID(c *gin.Context) {
	roleID := c.Param("id")

	var role models.Role
	if err := rc.db.Preload("Permissions").First(&role, "id = ?", roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role not found",
			Code:  "ROLE_NOT_FOUND",
		})
		return
	}

	response := models.ToRoleResponse(&role, true)
	c.JSON(http.StatusOK, response)
}

// Create godoc
// @Summary      Créer un rôle
// @Description  Crée un nouveau rôle (Admin uniquement)
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateRoleDTO true "Role data"
// @Success      201 {object} models.RoleResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Router       /admin/roles [post]
func (rc *RoleController) Create(c *gin.Context) {
	var dto models.CreateRoleDTO

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Vérifier si le code existe déjà
	var count int64
	rc.db.Model(&models.Role{}).Where("code = ?", dto.Code).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "role code already exists",
			Code:  "CODE_EXISTS",
		})
		return
	}

	// Créer le rôle
	role := models.Role{
		Name:        dto.Name,
		Code:        dto.Code,
		Description: dto.Description,
		Level:       models.RoleLevel(dto.Level),
		RequireMFA:  dto.RequireMFA,
		IsSystem:    false,
		IsActive:    true,
	}

	if err := rc.db.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to create role",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	rc.createAuditLog(c, models.AuditActionRoleCreate, "role", &role.ID, "SUCCESS", "Role created: "+role.Name)

	c.JSON(http.StatusCreated, models.ToRoleResponse(&role, false))
}

// Update godoc
// @Summary      Mettre à jour un rôle
// @Description  Met à jour les informations d'un rôle
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Role ID"
// @Param        request body models.UpdateRoleDTO true "Update data"
// @Success      200 {object} models.RoleResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/roles/{id} [put]
func (rc *RoleController) Update(c *gin.Context) {
	roleID := c.Param("id")

	var dto models.UpdateRoleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Récupérer le rôle
	var role models.Role
	if err := rc.db.First(&role, "id = ?", roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role not found",
			Code:  "ROLE_NOT_FOUND",
		})
		return
	}

	// Vérifier si c'est un rôle système
	if role.IsSystem {
		c.JSON(http.StatusForbidden, models.ErrorResponseDTO{
			Error: "cannot modify system role",
			Code:  "SYSTEM_ROLE",
		})
		return
	}

	// Mettre à jour les champs
	if dto.Name != nil {
		role.Name = *dto.Name
	}
	if dto.Description != nil {
		role.Description = *dto.Description
	}
	if dto.RequireMFA != nil {
		role.RequireMFA = *dto.RequireMFA
	}
	if dto.IsActive != nil {
		role.IsActive = *dto.IsActive
	}

	// Sauvegarder
	if err := rc.db.Save(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to update role",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	rc.createAuditLog(c, models.AuditActionRoleUpdate, "role", &role.ID, "SUCCESS", "Role updated: "+role.Name)

	c.JSON(http.StatusOK, models.ToRoleResponse(&role, false))
}

// Delete godoc
// @Summary      Supprimer un rôle
// @Description  Supprime un rôle (soft delete)
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Role ID"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/roles/{id} [delete]
func (rc *RoleController) Delete(c *gin.Context) {
	roleID := c.Param("id")

	var role models.Role
	if err := rc.db.First(&role, "id = ?", roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role not found",
			Code:  "ROLE_NOT_FOUND",
		})
		return
	}

	// Vérifier si c'est un rôle système
	if role.IsSystem {
		c.JSON(http.StatusForbidden, models.ErrorResponseDTO{
			Error: "cannot delete system role",
			Code:  "SYSTEM_ROLE",
		})
		return
	}

	// Vérifier si le rôle est utilisé
	var userCount int64
	rc.db.Model(&models.UserTenantRole{}).Where("role_id = ?", roleID).Count(&userCount)
	if userCount > 0 {
		c.JSON(http.StatusConflict, models.ErrorResponseDTO{
			Error:   "role is currently assigned to users",
			Code:    "ROLE_IN_USE",
			Details: map[string]interface{}{"users_count": userCount},
		})
		return
	}

	// Soft delete
	if err := rc.db.Delete(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to delete role",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	rc.createAuditLog(c, models.AuditActionRoleDelete, "role", &role.ID, "SUCCESS", "Role deleted: "+role.Name)

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "Role deleted successfully",
	})
}

// AssignPermissions godoc
// @Summary      Assigner des permissions à un rôle
// @Description  Assigne une liste de permissions à un rôle
// @Tags         roles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Role ID"
// @Param        request body models.AssignPermissionsDTO true "Permissions data"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/roles/{id}/permissions [post]
func (rc *RoleController) AssignPermissions(c *gin.Context) {
	roleID := c.Param("id")

	var dto models.AssignPermissionsDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Vérifier que le rôle existe
	var role models.Role
	if err := rc.db.First(&role, "id = ?", roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role not found",
			Code:  "ROLE_NOT_FOUND",
		})
		return
	}

	// Récupérer les permissions
	var permissions []models.Permission
	if err := rc.db.Find(&permissions, "id IN ?", dto.PermissionIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch permissions",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	if len(permissions) != len(dto.PermissionIDs) {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "some permissions not found",
			Code:  "INVALID_PERMISSIONS",
		})
		return
	}

	// Remplacer les permissions (clear + append)
	if err := rc.db.Model(&role).Association("Permissions").Replace(&permissions); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to assign permissions",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	rc.createAuditLog(c, models.AuditActionPermissionAssign, "role", &role.ID, "SUCCESS",
		"Permissions assigned to role: "+role.Name)

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "Permissions assigned successfully",
		Data: map[string]interface{}{
			"permissions_count": len(permissions),
		},
	})
}

// createAuditLog helper pour créer des logs d'audit
func (rc *RoleController) createAuditLog(c *gin.Context, action models.AuditAction, resource string, resourceID *string, status, description string) {
	userID := middleware.GetUserID(c)
	tenantID := middleware.GetTenantID(c)
	claims := middleware.GetClaims(c)

	auditLog := &models.AuditLog{
		UserID:      userID,
		TenantID:    tenantID,
		Action:      action,
		Resource:    resource,
		ResourceID:  resourceID,
		Level:       models.AuditLevelInfo,
		Status:      status,
		Description: description,
		IPAddress:   c.ClientIP(),
	}

	if claims != nil {
		auditLog.Username = claims.Email
	}

	rc.db.Create(auditLog)
}
