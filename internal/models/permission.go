package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ScopeType définit les types de portée
type ScopeType string

const (
	ScopeSelf     ScopeType = "SELF"
	ScopePatient  ScopeType = "PATIENT"
	ScopeService  ScopeType = "SERVICE"
	ScopePole     ScopeType = "POLE"
	ScopeHospital ScopeType = "HOSPITAL"
	ScopeGroup    ScopeType = "GROUP"
	ScopeSystem   ScopeType = "SYSTEM"
)

// Permission représente une permission dans le système
type Permission struct {
	ID          string    `gorm:"type:uuid;primary_key" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Code        string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"code"`
	Description string    `gorm:"type:text" json:"description"`
	Resource    string    `gorm:"type:varchar(50);not null;index" json:"resource"`
	Action      string    `gorm:"type:varchar(50);not null;index" json:"action"`
	Scope       ScopeType `gorm:"type:varchar(50);not null;index" json:"scope"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`

	// Relations
	Roles []Role `gorm:"many2many:role_permissions;" json:"roles,omitempty"`

	// Timestamps
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hook GORM
func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// TableName spécifie le nom de la table
func (Permission) TableName() string {
	return "permissions"
}

// CanAccessScope vérifie si cette permission peut accéder à un scope
func (p *Permission) CanAccessScope(targetScope ScopeType) bool {
	scopeHierarchy := map[ScopeType]int{
		ScopeSelf:     1,
		ScopePatient:  2,
		ScopeService:  3,
		ScopePole:     4,
		ScopeHospital: 5,
		ScopeGroup:    6,
		ScopeSystem:   7,
	}

	return scopeHierarchy[p.Scope] >= scopeHierarchy[targetScope]
}

// PermissionResponseDTO DTO pour la réponse d'une permission
type PermissionResponseDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Scope       string    `json:"scope"`
	IsSystem    bool      `json:"is_system"`
	IsActive    bool      `json:"is_active"`
	RolesCount  int       `json:"roles_count,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PermissionListDTO DTO simplifié pour les listes
type PermissionListDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
	Scope    string `json:"scope"`
}

// CreatePermissionDTO DTO pour créer une permission
type CreatePermissionDTO struct {
	Name        string `json:"name" binding:"required,min=3,max=255"`
	Code        string `json:"code" binding:"required,min=3,max=100"`
	Description string `json:"description"`
	Resource    string `json:"resource" binding:"required"`
	Action      string `json:"action" binding:"required"`
	Scope       string `json:"scope" binding:"required"`
}

// PermissionGroupDTO regroupe les permissions par ressource
type PermissionGroupDTO struct {
	Resource    string              `json:"resource"`
	Permissions []PermissionListDTO `json:"permissions"`
}

// ToPermissionResponse convertit une Permission en PermissionResponseDTO
func ToPermissionResponse(perm *Permission) *PermissionResponseDTO {
	rolesCount := 0
	if perm.Roles != nil {
		rolesCount = len(perm.Roles)
	}

	return &PermissionResponseDTO{
		ID:          perm.ID,
		Name:        perm.Name,
		Code:        perm.Code,
		Description: perm.Description,
		Resource:    perm.Resource,
		Action:      perm.Action,
		Scope:       string(perm.Scope),
		IsSystem:    perm.IsSystem,
		IsActive:    perm.IsActive,
		RolesCount:  rolesCount,
		CreatedAt:   perm.CreatedAt,
		UpdatedAt:   perm.UpdatedAt,
	}
}

// ToPermissionListDTO convertit une Permission en PermissionListDTO
func ToPermissionListDTO(perm *Permission) PermissionListDTO {
	return PermissionListDTO{
		ID:       perm.ID,
		Name:     perm.Name,
		Code:     perm.Code,
		Resource: perm.Resource,
		Action:   perm.Action,
		Scope:    string(perm.Scope),
	}
}
