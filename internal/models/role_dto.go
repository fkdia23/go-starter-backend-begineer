package models

import "time"

// ===================================
// DTOs pour les Rôles
// ===================================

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
	MaxSessionTime   int                 `json:"max_session_time"`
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
	Name           string `json:"name" binding:"required,min=3,max=100"`
	Code           string `json:"code" binding:"required,min=2,max=50"`
	Description    string `json:"description"`
	Level          int    `json:"level" binding:"required,min=1,max=8"`
	RequireMFA     bool   `json:"require_mfa"`
	MaxSessionTime *int   `json:"max_session_time"`
}

// UpdateRoleDTO DTO pour mettre à jour un rôle
type UpdateRoleDTO struct {
	Name           *string `json:"name" binding:"omitempty,min=3,max=100"`
	Description    *string `json:"description"`
	RequireMFA     *bool   `json:"require_mfa"`
	IsActive       *bool   `json:"is_active"`
	MaxSessionTime *int    `json:"max_session_time"`
}

// AssignPermissionsDTO DTO pour assigner des permissions à un rôle
type AssignPermissionsDTO struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1"`
}

// ToRoleResponse convertit un Role en RoleResponseDTO
func ToRoleResponse(role *Role, includePermissions bool) *RoleResponseDTO {
	dto := &RoleResponseDTO{
		ID:             role.ID,
		Name:           role.Name,
		Code:           role.Code,
		Description:    role.Description,
		Level:          int(role.Level),
		IsSystem:       role.IsSystem,
		RequireMFA:     role.RequireMFA,
		IsActive:       role.IsActive,
		MaxSessionTime: role.MaxSessionTime,
		CreatedAt:      role.CreatedAt,
		UpdatedAt:      role.UpdatedAt,
	}

	if includePermissions && len(role.Permissions) > 0 {
		dto.PermissionsCount = len(role.Permissions)
		dto.Permissions = make([]PermissionListDTO, len(role.Permissions))
		for i, perm := range role.Permissions {
			dto.Permissions[i] = ToPermissionListDTO(&perm)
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
