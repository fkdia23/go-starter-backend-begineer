package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleLevel définit les niveaux hiérarchiques des rôles
type RoleLevel int

const (
	RoleLevelPatient        RoleLevel = 1
	RoleLevelInterne        RoleLevel = 2
	RoleLevelInfirmier      RoleLevel = 3
	RoleLevelMedecin        RoleLevel = 4
	RoleLevelChefService    RoleLevel = 5
	RoleLevelDirecteur      RoleLevel = 6
	RoleLevelSuperDirecteur RoleLevel = 7
	RoleLevelAdmin          RoleLevel = 8
)

// Role représente un rôle dans le système
type Role struct {
	ID          string    `gorm:"type:uuid;primary_key" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;index" json:"name"`
	Code        string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Description string    `gorm:"type:text" json:"description"`
	Level       RoleLevel `gorm:"type:int;not null;index" json:"level"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"`
	RequireMFA  bool      `gorm:"default:false" json:"require_mfa"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`

	// Relations
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`

	// Timestamps
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hook GORM
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// TableName spécifie le nom de la table
func (Role) TableName() string {
	return "roles"
}

// IsHigherThan vérifie si ce rôle est plus élevé qu'un autre
func (r *Role) IsHigherThan(other *Role) bool {
	return r.Level > other.Level
}

// CanManageRole vérifie si ce rôle peut gérer un autre rôle
func (r *Role) CanManageRole(other *Role) bool {
	return r.Level >= other.Level
}

// RoleResponseDTO DTO pour la réponse d'un rôle
type RoleResponseDTO struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Code             string              `json:"code"`
	Description      string              `json:"description"`
	Level            int                 `json:"level"`
	IsSystem         bool                `json:"is_system"`
	RequireMFA       bool                `json:"require_mfa"`
	IsActive         bool                `json:"is_active"`
	PermissionsCount int                 `json:"permissions_count,omitempty"`
	Permissions      []PermissionListDTO `json:"permissions,omitempty"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}

// RoleListDTO DTO simplifié pour les listes
type RoleListDTO struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Code             string    `json:"code"`
	Level            int       `json:"level"`
	IsSystem         bool      `json:"is_system"`
	RequireMFA       bool      `json:"require_mfa"`
	PermissionsCount int       `json:"permissions_count"`
	CreatedAt        time.Time `json:"created_at"`
}

// CreateRoleDTO DTO pour créer un rôle
type CreateRoleDTO struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Description string `json:"description"`
	Level       int    `json:"level" binding:"required,min=1,max=8"`
	RequireMFA  bool   `json:"require_mfa"`
}

// UpdateRoleDTO DTO pour mettre à jour un rôle
type UpdateRoleDTO struct {
	Name        *string `json:"name" binding:"omitempty,min=3,max=100"`
	Description *string `json:"description"`
	RequireMFA  *bool   `json:"require_mfa"`
	IsActive    *bool   `json:"is_active"`
}

// AssignPermissionsDTO DTO pour assigner des permissions à un rôle
type AssignPermissionsDTO struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1"`
}

// ToRoleResponse convertit un Role en RoleResponseDTO
func ToRoleResponse(role *Role, includePermissions bool) *RoleResponseDTO {
	dto := &RoleResponseDTO{
		ID:          role.ID,
		Name:        role.Name,
		Code:        role.Code,
		Description: role.Description,
		Level:       int(role.Level),
		IsSystem:    role.IsSystem,
		RequireMFA:  role.RequireMFA,
		IsActive:    role.IsActive,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}

	if includePermissions && len(role.Permissions) > 0 {
		dto.PermissionsCount = len(role.Permissions)
		dto.Permissions = make([]PermissionListDTO, len(role.Permissions))
		for i, perm := range role.Permissions {
			dto.Permissions[i] = PermissionListDTO{
				ID:       perm.ID,
				Name:     perm.Name,
				Code:     perm.Code,
				Resource: perm.Resource,
				Action:   perm.Action,
				Scope:    string(perm.Scope),
			}
		}
	}

	return dto
}

// ToRoleListDTO convertit un Role en RoleListDTO
func ToRoleListDTO(role *Role, permCount int) *RoleListDTO {
	return &RoleListDTO{
		ID:               role.ID,
		Name:             role.Name,
		Code:             role.Code,
		Level:            int(role.Level),
		IsSystem:         role.IsSystem,
		RequireMFA:       role.RequireMFA,
		PermissionsCount: permCount,
		CreatedAt:        role.CreatedAt,
	}
}
