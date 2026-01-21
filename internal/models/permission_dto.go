package models

import "time"

// ===================================
// DTOs pour les Permissions
// ===================================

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
