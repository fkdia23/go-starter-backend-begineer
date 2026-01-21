package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"
)

// UserController gère les opérations sur les utilisateurs
type UserController struct {
	db *gorm.DB
}

// NewUserController crée un nouveau controller utilisateur
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{
		db: db,
	}
}

// GetAll godoc
// @Summary      Liste des utilisateurs
// @Description  Récupère tous les utilisateurs du tenant actif avec pagination
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "Numéro de page" default(1)
// @Param        page_size query int false "Taille de page" default(20)
// @Param        search query string false "Recherche par nom/email"
// @Success      200 {object} utils.PaginatedResponse
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      500 {object} models.ErrorResponseDTO
// @Router       /users [get]
func (uc *UserController) GetAll(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	// Pagination
	var pagination models.PaginationQueryDTO
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "invalid pagination parameters",
			Code:  "INVALID_PARAMS",
		})
		return
	}

	// Query de base
	query := uc.db.Table("users").
		Joins("INNER JOIN user_tenant_roles ON user_tenant_roles.user_id = users.id").
		Where("user_tenant_roles.tenant_id = ?", tenantID).
		Where("user_tenant_roles.is_active = ?", true).
		Distinct()

	// Recherche
	if pagination.Search != "" {
		search := "%" + pagination.Search + "%"
		query = query.Where(
			"users.first_name ILIKE ? OR users.last_name ILIKE ? OR users.email ILIKE ?",
			search, search, search,
		)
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

	// Récupérer les utilisateurs
	var users []models.User
	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch users",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Convertir en DTO
	userDTOs := make([]*models.UserResponseDTO, len(users))
	for i, user := range users {
		userDTOs[i] = models.ToUserResponse(&user)
	}

	// Réponse paginée
	response := utils.NewPaginatedResponse(userDTOs, pagination.Page, pagination.PageSize, total)
	c.JSON(http.StatusOK, response)
}

// GetByID godoc
// @Summary      Détails d'un utilisateur
// @Description  Récupère les détails d'un utilisateur par ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "User ID"
// @Success      200 {object} models.UserWithTenantsDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /users/{id} [get]
func (uc *UserController) GetByID(c *gin.Context) {
	userID := c.Param("id")
	tenantID := middleware.GetTenantID(c)

	// Vérifier que l'utilisateur a accès à ce tenant
	var count int64
	uc.db.Model(&models.UserTenantRole{}).
		Where("user_id = ?", userID).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		Count(&count)

	if count == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "user not found in this tenant",
			Code:  "USER_NOT_FOUND",
		})
		return
	}

	// Récupérer l'utilisateur
	var user models.User
	if err := uc.db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "user not found",
			Code:  "USER_NOT_FOUND",
		})
		return
	}

	// Récupérer les tenants de l'utilisateur
	var userTenantRoles []models.UserTenantRole
	uc.db.Preload("Tenant").
		Preload("Role").
		Where("user_id = ?", userID).
		Where("is_active = ?", true).
		Find(&userTenantRoles)

	// Construire la réponse
	userDTO := models.UserResponseDTO{
		ID:             user.ID,
		Email:          user.Email,
		Username:       user.Username,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		FullName:       user.FullName(),
		PhoneNumber:    user.PhoneNumber,
		NationalID:     user.NationalID,
		ProfessionalID: user.ProfessionalID,
		Specialty:      user.Specialty,
		Status:         string(user.Status),
		EmailVerified:  user.EmailVerified,
		MFAEnabled:     user.MFAEnabled,
		LastLogin:      user.LastLogin,
		CreatedAt:      user.CreatedAt,
		UpdatedAt:      user.UpdatedAt,
	}

	tenants := make([]models.UserTenantDTO, len(userTenantRoles))
	for i, utr := range userTenantRoles {
		tenants[i] = models.UserTenantDTO{
			TenantID:   utr.TenantID,
			TenantName: utr.Tenant.Name,
			TenantCode: utr.Tenant.Code,
			RoleID:     utr.RoleID,
			RoleName:   utr.Role.Name,
			RoleLevel:  int(utr.Role.Level),
			ScopeType:  string(utr.ScopeType),
			IsActive:   utr.IsActive,
			ValidFrom:  utr.ValidFrom,
			ValidTo:    utr.ValidTo,
		}
		if utr.ScopeID != nil {
			tenants[i].ScopeID = *utr.ScopeID
		}
	}

	response := models.UserWithTenantsDTO{
		UserResponseDTO: userDTO,
		Tenants:         tenants,
	}

	c.JSON(http.StatusOK, response)
}

// Create godoc
// @Summary      Créer un utilisateur
// @Description  Crée un nouvel utilisateur (Admin uniquement)
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateUserDTO true "User data"
// @Success      201 {object} models.UserResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Router       /users [post]
func (uc *UserController) Create(c *gin.Context) {
	var dto models.CreateUserDTO

	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Vérifier si l'email existe déjà
	var count int64
	uc.db.Model(&models.User{}).Where("email = ?", dto.Email).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "email already exists",
			Code:  "EMAIL_EXISTS",
		})
		return
	}

	// Hash du mot de passe
	hashedPassword, err := utils.HashPassword(dto.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to hash password",
			Code:  "INTERNAL_ERROR",
		})
		return
	}

	// Créer l'utilisateur
	passwordExpiry := time.Now().AddDate(0, 0, 90)
	user := models.User{
		Email:             dto.Email,
		Password:          hashedPassword,
		FirstName:         dto.FirstName,
		LastName:          dto.LastName,
		PhoneNumber:       dto.PhoneNumber,
		NationalID:        dto.NationalID,
		ProfessionalID:    dto.ProfessionalID,
		Specialty:         dto.Specialty,
		Status:            models.UserStatusActive,
		EmailVerified:     false,
		PasswordExpiresAt: &passwordExpiry,
	}

	if err := uc.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to create user",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Créer audit log
	uc.createAuditLog(c, models.AuditActionUserCreate, "user", &user.ID, "SUCCESS", "User created")

	c.JSON(http.StatusCreated, models.ToUserResponse(&user))
}

// Update godoc
// @Summary      Mettre à jour un utilisateur
// @Description  Met à jour les informations d'un utilisateur
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "User ID"
// @Param        request body models.UpdateUserDTO true "Update data"
// @Success      200 {object} models.UserResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /users/{id} [put]
func (uc *UserController) Update(c *gin.Context) {
	userID := c.Param("id")

	var dto models.UpdateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Récupérer l'utilisateur
	var user models.User
	if err := uc.db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "user not found",
			Code:  "USER_NOT_FOUND",
		})
		return
	}

	// Mettre à jour les champs
	if dto.FirstName != "" {
		user.FirstName = dto.FirstName
	}
	if dto.LastName != "" {
		user.LastName = dto.LastName
	}
	if dto.PhoneNumber != "" {
		user.PhoneNumber = dto.PhoneNumber
	}
	if dto.NationalID != "" {
		user.NationalID = dto.NationalID
	}
	if dto.ProfessionalID != "" {
		user.ProfessionalID = dto.ProfessionalID
	}
	if dto.Specialty != "" {
		user.Specialty = dto.Specialty
	}
	if dto.Status != nil {
		user.Status = models.UserStatus(*dto.Status)
	}
	if dto.MFAEnabled != nil {
		user.MFAEnabled = *dto.MFAEnabled
	}

	// Sauvegarder
	if err := uc.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to update user",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	uc.createAuditLog(c, models.AuditActionUserUpdate, "user", &user.ID, "SUCCESS", "User updated")

	c.JSON(http.StatusOK, models.ToUserResponse(&user))
}

// Delete godoc
// @Summary      Supprimer un utilisateur
// @Description  Supprime un utilisateur (soft delete)
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "User ID"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /users/{id} [delete]
func (uc *UserController) Delete(c *gin.Context) {
	userID := c.Param("id")

	// Vérifier que l'utilisateur existe
	var user models.User
	if err := uc.db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "user not found",
			Code:  "USER_NOT_FOUND",
		})
		return
	}

	// Soft delete
	if err := uc.db.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to delete user",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	uc.createAuditLog(c, models.AuditActionUserDelete, "user", &user.ID, "SUCCESS", "User deleted")

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "User deleted successfully",
	})
}

// AssignRole godoc
// @Summary      Assigner un rôle
// @Description  Assigne un rôle à un utilisateur dans un tenant
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "User ID"
// @Param        request body models.AssignRoleDTO true "Role assignment data"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      403 {object} models.ErrorResponseDTO
// @Router       /users/{id}/assign-role [post]
func (uc *UserController) AssignRole(c *gin.Context) {
	userID := c.Param("id")
	currentUserID := middleware.GetUserID(c)

	var dto models.AssignRoleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Vérifier que l'utilisateur existe
	var user models.User
	if err := uc.db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "user not found",
			Code:  "USER_NOT_FOUND",
		})
		return
	}

	// Vérifier que le rôle existe
	var role models.Role
	if err := uc.db.First(&role, "id = ?", dto.RoleID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role not found",
			Code:  "ROLE_NOT_FOUND",
		})
		return
	}

	// Vérifier que le tenant existe
	var tenant models.Tenant
	if err := uc.db.First(&tenant, "id = ?", dto.TenantID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "tenant not found",
			Code:  "TENANT_NOT_FOUND",
		})
		return
	}

	// Créer le UserTenantRole
	validFrom := time.Now()
	if dto.ValidFrom != nil {
		validFrom = *dto.ValidFrom
	}

	utr := models.UserTenantRole{
		UserID:       userID,
		TenantID:     dto.TenantID,
		RoleID:       dto.RoleID,
		ScopeType:    models.ScopeHospital, // Default
		ValidFrom:    validFrom,
		ValidTo:      dto.ValidTo,
		IsActive:     true,
		Status:       "ACTIVE",
		AssignedBy:   &currentUserID,
		AssignReason: dto.Reason,
	}

	if dto.ScopeType != nil {
		utr.ScopeType = *dto.ScopeType
	}
	if dto.ScopeID != nil {
		utr.ScopeID = dto.ScopeID
	}

	// Vérifier si existe déjà
	var existing models.UserTenantRole
	err := uc.db.Where("user_id = ? AND tenant_id = ? AND role_id = ?", userID, dto.TenantID, dto.RoleID).
		First(&existing).Error

	if err == nil {
		// Mettre à jour l'existant
		existing.IsActive = true
		existing.Status = "ACTIVE"
		existing.ValidFrom = validFrom
		existing.ValidTo = dto.ValidTo
		uc.db.Save(&existing)
	} else {
		// Créer nouveau
		if err := uc.db.Create(&utr).Error; err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
				Error: "failed to assign role",
				Code:  "DATABASE_ERROR",
			})
			return
		}
	}

	// Audit log
	uc.createAuditLog(c, models.AuditActionRoleAssign, "user_tenant_role", &userID, "SUCCESS",
		"Role "+role.Name+" assigned to user in tenant "+tenant.Name)

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "Role assigned successfully",
	})
}

// RevokeRole godoc
// @Summary      Révoquer un rôle
// @Description  Révoque un rôle d'un utilisateur dans un tenant
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "User ID"
// @Param        request body models.RevokeRoleDTO true "Role revocation data"
// @Success      200 {object} models.SuccessResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /users/{id}/revoke-role [post]
func (uc *UserController) RevokeRole(c *gin.Context) {
	userID := c.Param("id")

	var dto models.RevokeRoleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Trouver le UserTenantRole
	var utr models.UserTenantRole
	if err := uc.db.Where("user_id = ? AND tenant_id = ? AND role_id = ?",
		userID, dto.TenantID, dto.RoleID).First(&utr).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "role assignment not found",
			Code:  "ASSIGNMENT_NOT_FOUND",
		})
		return
	}

	// Désactiver
	utr.IsActive = false
	utr.Status = "REVOKED"
	now := time.Now()
	utr.ValidTo = &now

	if err := uc.db.Save(&utr).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to revoke role",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Audit log
	uc.createAuditLog(c, models.AuditActionRoleRevoke, "user_tenant_role", &userID, "SUCCESS",
		"Role revoked: "+dto.Reason)

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "Role revoked successfully",
	})
}

// createAuditLog helper pour créer des logs d'audit
func (uc *UserController) createAuditLog(c *gin.Context, action models.AuditAction, resource string, resourceID *string, status, description string) {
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

	uc.db.Create(auditLog)
}
