package rbac

import (
	"errors"
	"fmt"
	"strings"

	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"

	"gorm.io/gorm"
)

var (
	ErrPermissionDenied  = errors.New("permission denied")
	ErrInvalidPermission = errors.New("invalid permission format")
	ErrTenantMismatch    = errors.New("tenant mismatch")
	ErrScopeViolation    = errors.New("scope violation")
	ErrRoleNotFound      = errors.New("role not found")
)

// PermissionChecker vérifie les permissions RBAC
type PermissionChecker struct {
	db *gorm.DB
}

// NewPermissionChecker crée un nouveau vérificateur de permissions
func NewPermissionChecker(db *gorm.DB) *PermissionChecker {
	return &PermissionChecker{
		db: db,
	}
}

// PermissionRequest représente une demande de vérification de permission
type PermissionRequest struct {
	UserID      string
	TenantID    string
	Action      string           // read, write, delete, manage
	Resource    string           // patient, dossier, prescription
	ResourceID  *string          // ID de la ressource (optionnel)
	Scope       models.ScopeType // SELF, SERVICE, HOSPITAL, etc.
	ScopeID     *string          // ID du scope (service, pole, etc.)
	IsEmergency bool             // Accès d'urgence (break-glass)
}

// Check vérifie si une permission est accordée
func (pc *PermissionChecker) Check(req *PermissionRequest) error {
	// 1. Récupérer le UserTenantRole actif
	var utr models.UserTenantRole
	err := pc.db.Preload("Role.Permissions").
		Where("user_id = ?", req.UserID).
		Where("tenant_id = ?", req.TenantID).
		Where("is_active = ?", true).
		Where("valid_from <= NOW()").
		Where("valid_to IS NULL OR valid_to > NOW()").
		First(&utr).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPermissionDenied
		}
		return err
	}

	// 2. Construire le code de permission requis
	permissionCode := fmt.Sprintf("%s:%s:%s", req.Action, req.Resource, req.Scope)

	// 3. Vérifier si le rôle a cette permission
	hasPermission := false
	var matchedPermission *models.Permission

	for _, perm := range utr.Role.Permissions {
		if perm.Code == permissionCode {
			hasPermission = true
			matchedPermission = &perm
			break
		}

		// Vérifier aussi les permissions wildcards
		if pc.matchesWildcard(perm.Code, permissionCode) {
			hasPermission = true
			matchedPermission = &perm
			break
		}
	}

	if !hasPermission {
		return ErrPermissionDenied
	}

	// 4. Vérifier le scope
	if matchedPermission != nil {
		if !matchedPermission.CanAccessScope(req.Scope) {
			return ErrScopeViolation
		}
	}

	// 5. Vérifier le scope spécifique de l'utilisateur
	if utr.ScopeType != "" && req.Scope != models.ScopeSelf {
		// L'utilisateur a un scope limité (ex: SERVICE)
		if !pc.isScopeCompatible(utr.ScopeType, utr.ScopeID, req.Scope, req.ScopeID) {
			return ErrScopeViolation
		}
	}

	return nil
}

// CheckWithClaims vérifie une permission en utilisant des JWT claims
func (pc *PermissionChecker) CheckWithClaims(claims *utils.JWTClaims, req *PermissionRequest) error {
	// Vérifier que le tenant correspond
	if claims.TenantID != req.TenantID {
		return ErrTenantMismatch
	}

	// Construire le code de permission
	permissionCode := fmt.Sprintf("%s:%s:%s", req.Action, req.Resource, req.Scope)

	// Vérifier dans les permissions du token
	if !claims.HasPermission(permissionCode) {
		// Vérifier les wildcards
		hasWildcard := false
		for _, perm := range claims.Permissions {
			if pc.matchesWildcard(perm, permissionCode) {
				hasWildcard = true
				break
			}
		}

		if !hasWildcard {
			return ErrPermissionDenied
		}
	}

	// Vérifier le scope du token
	if claims.ScopeType != "" && req.Scope != models.ScopeSelf {
		scopeID := ""
		if req.ScopeID != nil {
			scopeID = *req.ScopeID
		}

		if !pc.isScopeCompatible(models.ScopeType(claims.ScopeType), &claims.ScopeID, req.Scope, &scopeID) {
			return ErrScopeViolation
		}
	}

	return nil
}

// GetUserPermissions récupère toutes les permissions d'un utilisateur dans un tenant
func (pc *PermissionChecker) GetUserPermissions(userID, tenantID string) ([]models.Permission, error) {
	var permissions []models.Permission

	err := pc.db.Table("permissions").
		Joins("INNER JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("INNER JOIN user_tenant_roles ON user_tenant_roles.role_id = role_permissions.role_id").
		Where("user_tenant_roles.user_id = ?", userID).
		Where("user_tenant_roles.tenant_id = ?", tenantID).
		Where("user_tenant_roles.is_active = ?", true).
		Where("user_tenant_roles.valid_from <= NOW()").
		Where("user_tenant_roles.valid_to IS NULL OR user_tenant_roles.valid_to > NOW()").
		Distinct().
		Find(&permissions).Error

	return permissions, err
}

// GetUserRole récupère le rôle actif d'un utilisateur dans un tenant
func (pc *PermissionChecker) GetUserRole(userID, tenantID string) (*models.Role, error) {
	var utr models.UserTenantRole

	err := pc.db.Preload("Role.Permissions").
		Where("user_id = ?", userID).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		Where("valid_from <= NOW()").
		Where("valid_to IS NULL OR valid_to > NOW()").
		First(&utr).Error

	if err != nil {
		return nil, err
	}

	return &utr.Role, nil
}

// matchesWildcard vérifie si une permission avec wildcard correspond
func (pc *PermissionChecker) matchesWildcard(pattern, permission string) bool {
	// Supporte les patterns comme:
	// - "read:*:service" (toutes les ressources en lecture)
	// - "write:patient:*" (écriture patient sur tous les scopes)
	// - "*:patient:self" (toutes actions sur patient en scope SELF)

	patternParts := strings.Split(pattern, ":")
	permParts := strings.Split(permission, ":")

	if len(patternParts) != len(permParts) {
		return false
	}

	for i := range patternParts {
		if patternParts[i] != "*" && patternParts[i] != permParts[i] {
			return false
		}
	}

	return true
}

// isScopeCompatible vérifie si un scope utilisateur est compatible avec un scope requis
func (pc *PermissionChecker) isScopeCompatible(userScope models.ScopeType, userScopeID *string, reqScope models.ScopeType, reqScopeID *string) bool {
	// Hiérarchie des scopes
	scopeHierarchy := map[models.ScopeType]int{
		models.ScopeSelf:     1,
		models.ScopePatient:  2,
		models.ScopeService:  3,
		models.ScopePole:     4,
		models.ScopeHospital: 5,
		models.ScopeGroup:    6,
		models.ScopeSystem:   7,
	}

	userLevel := scopeHierarchy[userScope]
	reqLevel := scopeHierarchy[reqScope]

	// Le scope utilisateur doit être >= au scope requis
	if userLevel < reqLevel {
		return false
	}

	// Si même niveau de scope, vérifier l'ID
	if userLevel == reqLevel {
		if userScopeID != nil && reqScopeID != nil {
			return *userScopeID == *reqScopeID
		}
	}

	return true
}

// CanManageUser vérifie si un utilisateur peut gérer un autre utilisateur
func (pc *PermissionChecker) CanManageUser(managerID, targetUserID, tenantID string) (bool, error) {
	// Récupérer les rôles
	managerRole, err := pc.GetUserRole(managerID, tenantID)
	if err != nil {
		return false, err
	}

	targetRole, err := pc.GetUserRole(targetUserID, tenantID)
	if err != nil {
		return false, err
	}

	// Un utilisateur peut gérer quelqu'un de niveau inférieur
	return managerRole.IsHigherThan(targetRole), nil
}

// ParsePermission parse un code de permission
func ParsePermission(code string) (action, resource, scope string, err error) {
	parts := strings.Split(code, ":")
	if len(parts) != 3 {
		return "", "", "", ErrInvalidPermission
	}

	return parts[0], parts[1], parts[2], nil
}

// BuildPermissionCode construit un code de permission
func BuildPermissionCode(action, resource, scope string) string {
	return fmt.Sprintf("%s:%s:%s", action, resource, scope)
}
