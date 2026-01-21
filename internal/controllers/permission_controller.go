package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"start_golang_backend_beginner/internal/models"
)

// PermissionController gère les opérations sur les permissions
type PermissionController struct {
	db *gorm.DB
}

// NewPermissionController crée un nouveau controller de permissions
func NewPermissionController(db *gorm.DB) *PermissionController {
	return &PermissionController{
		db: db,
	}
}

// GetAll godoc
// @Summary      Liste des permissions
// @Description  Récupère toutes les permissions disponibles
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        resource query string false "Filtrer par ressource"
// @Param        action query string false "Filtrer par action"
// @Param        scope query string false "Filtrer par scope"
// @Param        group_by query string false "Grouper par (resource, action, scope)"
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      500 {object} models.ErrorResponseDTO
// @Router       /admin/permissions [get]
func (pc *PermissionController) GetAll(c *gin.Context) {
	// Filtres
	resource := c.Query("resource")
	action := c.Query("action")
	scope := c.Query("scope")
	groupBy := c.Query("group_by")

	// Query de base
	query := pc.db.Model(&models.Permission{}).Where("is_active = ?", true)

	// Appliquer les filtres
	if resource != "" {
		query = query.Where("resource = ?", resource)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if scope != "" {
		query = query.Where("scope = ?", scope)
	}

	// Récupérer les permissions
	var permissions []models.Permission
	if err := query.Order("resource ASC, action ASC, scope ASC").Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to fetch permissions",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	// Convertir en DTO
	permissionDTOs := make([]models.PermissionListDTO, len(permissions))
	for i, perm := range permissions {
		permissionDTOs[i] = models.ToPermissionListDTO(&perm)
	}

	// Grouper si demandé
	if groupBy != "" {
		grouped := pc.groupPermissions(permissionDTOs, groupBy)
		c.JSON(http.StatusOK, gin.H{
			"grouped_by": groupBy,
			"groups":     grouped,
			"total":      len(permissionDTOs),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": permissionDTOs,
		"total":       len(permissionDTOs),
	})
}

// GetByID godoc
// @Summary      Détails d'une permission
// @Description  Récupère les détails d'une permission
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Permission ID"
// @Success      200 {object} models.PermissionResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Failure      404 {object} models.ErrorResponseDTO
// @Router       /admin/permissions/{id} [get]
func (pc *PermissionController) GetByID(c *gin.Context) {
	permissionID := c.Param("id")

	var permission models.Permission
	if err := pc.db.Preload("Roles").First(&permission, "id = ?", permissionID).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponseDTO{
			Error: "permission not found",
			Code:  "PERMISSION_NOT_FOUND",
		})
		return
	}

	response := models.ToPermissionResponse(&permission)
	c.JSON(http.StatusOK, response)
}

// GetResources godoc
// @Summary      Liste des ressources
// @Description  Récupère la liste unique des ressources disponibles
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} models.ErrorResponseDTO
// @Router       /admin/permissions/resources [get]
func (pc *PermissionController) GetResources(c *gin.Context) {
	var resources []string
	pc.db.Model(&models.Permission{}).
		Distinct("resource").
		Where("is_active = ?", true).
		Order("resource ASC").
		Pluck("resource", &resources)

	c.JSON(http.StatusOK, gin.H{
		"resources": resources,
		"total":     len(resources),
	})
}

// GetActions godoc
// @Summary      Liste des actions
// @Description  Récupère la liste unique des actions disponibles
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} models.ErrorResponseDTO
// @Router       /admin/permissions/actions [get]
func (pc *PermissionController) GetActions(c *gin.Context) {
	var actions []string
	pc.db.Model(&models.Permission{}).
		Distinct("action").
		Where("is_active = ?", true).
		Order("action ASC").
		Pluck("action", &actions)

	c.JSON(http.StatusOK, gin.H{
		"actions": actions,
		"total":   len(actions),
	})
}

// GetScopes godoc
// @Summary      Liste des scopes
// @Description  Récupère la liste des scopes disponibles
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} models.ErrorResponseDTO
// @Router       /admin/permissions/scopes [get]
func (pc *PermissionController) GetScopes(c *gin.Context) {
	scopes := []map[string]interface{}{
		{"value": "SELF", "label": "Soi-même", "level": 1},
		{"value": "PATIENT", "label": "Patient", "level": 2},
		{"value": "SERVICE", "label": "Service", "level": 3},
		{"value": "POLE", "label": "Pôle", "level": 4},
		{"value": "HOSPITAL", "label": "Hôpital", "level": 5},
		{"value": "GROUP", "label": "Groupe", "level": 6},
		{"value": "SYSTEM", "label": "Système", "level": 7},
	}

	c.JSON(http.StatusOK, gin.H{
		"scopes": scopes,
		"total":  len(scopes),
	})
}

// Create godoc
// @Summary      Créer une permission
// @Description  Crée une nouvelle permission (Admin uniquement)
// @Tags         permissions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreatePermissionDTO true "Permission data"
// @Success      201 {object} models.PermissionResponseDTO
// @Failure      400 {object} models.ErrorResponseDTO
// @Failure      401 {object} models.ErrorResponseDTO
// @Router       /admin/permissions [post]
func (pc *PermissionController) Create(c *gin.Context) {
	var dto models.CreatePermissionDTO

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
	pc.db.Model(&models.Permission{}).Where("code = ?", dto.Code).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "permission code already exists",
			Code:  "CODE_EXISTS",
		})
		return
	}

	// Créer la permission
	permission := models.Permission{
		Name:        dto.Name,
		Code:        dto.Code,
		Description: dto.Description,
		Resource:    dto.Resource,
		Action:      dto.Action,
		Scope:       models.ScopeType(dto.Scope),
		IsSystem:    false,
		IsActive:    true,
	}

	if err := pc.db.Create(&permission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to create permission",
			Code:  "DATABASE_ERROR",
		})
		return
	}

	c.JSON(http.StatusCreated, models.ToPermissionResponse(&permission))
}

// groupPermissions groupe les permissions selon le critère
func (pc *PermissionController) groupPermissions(permissions []models.PermissionListDTO, groupBy string) interface{} {
	grouped := make(map[string][]models.PermissionListDTO)

	for _, perm := range permissions {
		var key string
		switch groupBy {
		case "resource":
			key = perm.Resource
		case "action":
			key = perm.Action
		case "scope":
			key = perm.Scope
		default:
			key = perm.Resource
		}

		grouped[key] = append(grouped[key], perm)
	}

	// Convertir en slice pour un meilleur format JSON
	result := make([]models.PermissionGroupDTO, 0, len(grouped))
	for key, perms := range grouped {
		result = append(result, models.PermissionGroupDTO{
			Resource:    key,
			Permissions: perms,
		})
	}

	return result
}
