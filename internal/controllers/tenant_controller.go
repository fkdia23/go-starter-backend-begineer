package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"
)

// TenantController gère les opérations sur les tenants
type TenantController struct {
	db *gorm.DB
}

// NewTenantController crée un nouveau controller de tenants
func NewTenantController(db *gorm.DB) *TenantController {
	return &TenantController{
		db: db,
	}
}

// GetMyTenants godoc
// @Summary      Mes tenants
// @Description  Récupère la liste des tenants accessibles par l'utilisateur connecté
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      500 {object} models.ErrorResponseDTO
// @Router       /tenants/my-tenants [get]
func (tc *TenantController) GetMyTenants(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// Récupérer les tenants de l'utilisateur avec leurs rôles
	var userTenantRoles []models.UserTenantRole
	if err := tc.db.
		Preload("Tenant").
		Preload("Role").
		Preload("Service").
		Preload("Pole").
		Where("user_id = ?", userID).
		Where("is_active = ?", true).
		Where("valid_from <= NOW()").
		Where("valid_to IS NULL OR valid_to > NOW()").
		Find(&userTenantRoles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch tenants",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Convertir en DTO
	tenantDTOs := make([]models.MyTenantDTO, len(userTenantRoles))
	for i, utr := range userTenantRoles {
		dto := models.MyTenantDTO{
			TenantID:    utr.TenantID,
			TenantName:  utr.Tenant.Name,
			TenantCode:  utr.Tenant.Code,
			TenantType:  string(utr.Tenant.Type),
			Role:        *models.ToRoleListDTO(&utr.Role, 0),
			ScopeType:   string(utr.ScopeType),
			IsActive:    utr.IsActive,
			AccessSince: utr.ValidFrom,
			AccessUntil: utr.ValidTo,
		}

		// Ajouter le scope name
		if utr.ScopeID != nil {
			dto.ScopeID = *utr.ScopeID

			if utr.ScopeType == models.ScopeService && utr.Service != nil {
				dto.ScopeName = utr.Service.Name
			} else if utr.ScopeType == models.ScopePole && utr.Pole != nil {
				dto.ScopeName = utr.Pole.Name
			}
		}

		tenantDTOs[i] = dto
	}

	c.JSON(http.StatusOK, gin.H{
		"tenants": tenantDTOs,
		"total":   len(tenantDTOs),
	})
}

// GetAll godoc
// @Summary      Liste des tenants
// @Description  Récupère tous les tenants (Admin uniquement)
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "Numéro de page" default(1)
// @Param        page_size query int false "Taille de page" default(20)
// @Param        search query string false "Recherche par nom/code"
// @Param        type query string false "Filtrer par type"
// @Param        status query string false "Filtrer par status"
// @Success      200 {object} utils.PaginatedResponse
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Failure      500 {object} models.ErrorResponseDTO
// @Router       /admin/tenants [get]
func (tc *TenantController) GetAll(c *gin.Context) {
	// Pagination
	var pagination models.PaginationQueryDTO
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "invalid pagination parameters",
			Code:  "INVALID_PARAMS",
		})
		return
	}

	// Filtres
	tenantType := c.Query("type")
	status := c.Query("status")

	// Query de base
	query := tc.db.Model(&models.Tenant{})

	// Recherche
	if pagination.Search != "" {
		search := "%" + pagination.Search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ? OR city ILIKE ?", search, search, search)
	}

	// Filtres
	if tenantType != "" {
		query = query.Where("type = ?", tenantType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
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

	// Récupérer les tenants
	var tenants []models.Tenant
	if err := query.Find(&tenants).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch tenants",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Convertir en DTO avec comptage des utilisateurs
	tenantDTOs := make([]*models.TenantListDTO, len(tenants))
	for i, tenant := range tenants {
		// Compter les utilisateurs actifs
		var usersCount int64
		tc.db.Model(&models.UserTenantRole{}).
			Where("tenant_id = ?", tenant.ID).
			Where("is_active = ?", true).
			Count(&usersCount)

		tenantDTOs[i] = models.ToTenantListDTO(&tenant, int(usersCount))
	}

	// Réponse paginée
	response := utils.NewPaginatedResponse(tenantDTOs, pagination.Page, pagination.PageSize, total)
	c.JSON(http.StatusOK, response)
}

// GetByID godoc
// @Summary      Détails d'un tenant
// @Description  Récupère les détails d'un tenant
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Tenant ID"
// @Success      200 {object} models.TenantResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/tenants/{id} [get]
func (tc *TenantController) GetByID(c *gin.Context) {
	tenantID := c.Param("id")

	var tenant models.Tenant
	if err := tc.db.First(&tenant, "id = ?", tenantID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "tenant not found",
			Code:  "TENANT_NOT_FOUND",
		})
		return
	}

	// Compter les utilisateurs
	var usersCount int64
	tc.db.Model(&models.UserTenantRole{}).
		Where("tenant_id = ?", tenant.ID).
		Where("is_active = ?", true).
		Count(&usersCount)

	response := models.ToTenantResponse(&tenant, int(usersCount))
	c.JSON(http.StatusOK, response)
}

// Create godoc
// @Summary      Créer un tenant
// @Description  Crée un nouveau tenant (Admin uniquement)
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateTenantDTO true "Tenant data"
// @Success      201 {object} models.TenantResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Router       /admin/tenants [post]
func (tc *TenantController) Create(c *gin.Context) {
	var dto models.CreateTenantDTO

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
	tc.db.Model(&models.Tenant{}).Where("code = ?", dto.Code).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "tenant code already exists",
			Code:  "CODE_EXISTS",
		})
		return
	}

	// Créer le tenant
	tenant := models.Tenant{
		Name:        dto.Name,
		Code:        dto.Code,
		Type:        models.TenantType(dto.Type),
		Address:     dto.Address,
		City:        dto.City,
		Country:     dto.Country,
		Phone:       dto.Phone,
		Email:       dto.Email,
		Website:     dto.Website,
		MFARequired: dto.MFARequired,
		Status:      models.TenantStatusActive,
	}

	if err := tc.db.Create(&tenant).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to create tenant",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	tc.createAuditLog(c, models.AuditActionTenantCreate, "tenant", &tenant.ID, "SUCCESS", "Tenant created: "+tenant.Name)

	c.JSON(http.StatusCreated, models.ToTenantResponse(&tenant, 0))
}

// Update godoc
// @Summary      Mettre à jour un tenant
// @Description  Met à jour les informations d'un tenant
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Tenant ID"
// @Param        request body models.UpdateTenantDTO true "Update data"
// @Success      200 {object} models.TenantResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/tenants/{id} [put]
func (tc *TenantController) Update(c *gin.Context) {
	tenantID := c.Param("id")

	var dto models.UpdateTenantDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Récupérer le tenant
	var tenant models.Tenant
	if err := tc.db.First(&tenant, "id = ?", tenantID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "tenant not found",
			Code:  "TENANT_NOT_FOUND",
		})
		return
	}

	// Mettre à jour les champs
	if dto.Name != nil {
		tenant.Name = *dto.Name
	}
	if dto.Status != nil {
		tenant.Status = models.TenantStatus(*dto.Status)
	}
	if dto.Address != nil {
		tenant.Address = *dto.Address
	}
	if dto.City != nil {
		tenant.City = *dto.City
	}
	if dto.Country != nil {
		tenant.Country = *dto.Country
	}
	if dto.Phone != nil {
		tenant.Phone = *dto.Phone
	}
	if dto.Email != nil {
		tenant.Email = *dto.Email
	}
	if dto.Website != nil {
		tenant.Website = *dto.Website
	}
	if dto.Logo != nil {
		tenant.Logo = *dto.Logo
	}
	if dto.MFARequired != nil {
		tenant.MFARequired = *dto.MFARequired
	}

	// Sauvegarder
	if err := tc.db.Save(&tenant).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to update tenant",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	tc.createAuditLog(c, models.AuditActionTenantUpdate, "tenant", &tenant.ID, "SUCCESS", "Tenant updated: "+tenant.Name)

	// Compter les utilisateurs
	var usersCount int64
	tc.db.Model(&models.UserTenantRole{}).
		Where("tenant_id = ?", tenant.ID).
		Where("is_active = ?", true).
		Count(&usersCount)

	c.JSON(http.StatusOK, models.ToTenantResponse(&tenant, int(usersCount)))
}

// Delete godoc
// @Summary      Supprimer un tenant
// @Description  Supprime un tenant (soft delete)
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Tenant ID"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/tenants/{id} [delete]
func (tc *TenantController) Delete(c *gin.Context) {
	tenantID := c.Param("id")

	var tenant models.Tenant
	if err := tc.db.First(&tenant, "id = ?", tenantID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "tenant not found",
			Code:  "TENANT_NOT_FOUND",
		})
		return
	}

	// Vérifier si le tenant a des utilisateurs actifs
	var usersCount int64
	tc.db.Model(&models.UserTenantRole{}).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		Count(&usersCount)

	if usersCount > 0 {
		c.JSON(http.StatusConflict, models.ErrorResponseDTO{
			Error:   "tenant has active users",
			Code:    "TENANT_IN_USE",
			Details: map[string]interface{}{"users_count": usersCount},
		})
		return
	}

	// Soft delete
	if err := tc.db.Delete(&tenant).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to delete tenant",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	tc.createAuditLog(c, models.AuditActionTenantDelete, "tenant", &tenant.ID, "SUCCESS", "Tenant deleted: "+tenant.Name)

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "Tenant deleted successfully",
	})
}

// createAuditLog helper pour créer des logs d'audit
func (tc *TenantController) createAuditLog(c *gin.Context, action models.AuditAction, resource string, resourceID *string, status, description string) {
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

	tc.db.Create(auditLog)
}
