package models

import "time"

// ========================================
// AUTH DTOs
// ========================================

// LoginDTO représente les données de connexion
type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	TenantID string `json:"tenant_id,omitempty"`
}

// RegisterDTO représente les données d'inscription
type RegisterDTO struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	FirstName   string `json:"first_name" binding:"required,min=2"`
	LastName    string `json:"last_name" binding:"required,min=2"`
	PhoneNumber string `json:"phone_number,omitempty"`
	NationalID  string `json:"national_id,omitempty"`
	Specialty   string `json:"specialty,omitempty"`
}

// SelectTenantDTO pour la sélection de tenant
type SelectTenantDTO struct {
	UserID   string `json:"user_id" binding:"required,uuid"`
	TenantID string `json:"tenant_id" binding:"required,uuid"`
}

// RefreshTokenDTO pour le renouvellement de token
type RefreshTokenDTO struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ChangePasswordDTO pour le changement de mot de passe
type ChangePasswordDTO struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// VerifyMFADTO pour la vérification MFA
type VerifyMFADTO struct {
	MFAToken string `json:"mfa_token" binding:"required"`
	Code     string `json:"code" binding:"required,len=6"`
}

// ========================================
// USER DTOs
// ========================================

// CreateUserDTO pour créer un utilisateur
type CreateUserDTO struct {
	Email          string `json:"email" binding:"required,email"`
	Password       string `json:"password" binding:"required,min=8"`
	FirstName      string `json:"first_name" binding:"required,min=2"`
	LastName       string `json:"last_name" binding:"required,min=2"`
	PhoneNumber    string `json:"phone_number,omitempty"`
	NationalID     string `json:"national_id,omitempty"`
	ProfessionalID string `json:"professional_id,omitempty"`
	Specialty      string `json:"specialty,omitempty"`
}

// UpdateUserDTO pour mettre à jour un utilisateur
type UpdateUserDTO struct {
	FirstName      string  `json:"first_name,omitempty"`
	LastName       string  `json:"last_name,omitempty"`
	PhoneNumber    string  `json:"phone_number,omitempty"`
	NationalID     string  `json:"national_id,omitempty"`
	ProfessionalID string  `json:"professional_id,omitempty"`
	Specialty      string  `json:"specialty,omitempty"`
	Status         *string `json:"status,omitempty"`
	MFAEnabled     *bool   `json:"mfa_enabled,omitempty"`
}

// AssignRoleDTO pour assigner un rôle à un utilisateur
type AssignRoleDTO struct {
	TenantID  string     `json:"tenant_id" binding:"required,uuid"`
	RoleID    string     `json:"role_id" binding:"required,uuid"`
	ScopeType *ScopeType `json:"scope_type,omitempty"`
	ScopeID   *string    `json:"scope_id,omitempty"`
	ValidFrom *time.Time `json:"valid_from,omitempty"`
	ValidTo   *time.Time `json:"valid_to,omitempty"`
	Reason    string     `json:"reason,omitempty"`
}

// RevokeRoleDTO pour révoquer un rôle
type RevokeRoleDTO struct {
	TenantID string `json:"tenant_id" binding:"required,uuid"`
	RoleID   string `json:"role_id" binding:"required,uuid"`
	Reason   string `json:"reason,omitempty"`
}

// UserResponseDTO représente la réponse utilisateur
type UserResponseDTO struct {
	ID             string     `json:"id"`
	Email          string     `json:"email"`
	Username       string     `json:"username,omitempty"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	FullName       string     `json:"full_name"`
	PhoneNumber    string     `json:"phone_number,omitempty"`
	NationalID     string     `json:"national_id,omitempty"`
	ProfessionalID string     `json:"professional_id,omitempty"`
	Specialty      string     `json:"specialty,omitempty"`
	Status         string     `json:"status"`
	EmailVerified  bool       `json:"email_verified"`
	MFAEnabled     bool       `json:"mfa_enabled"`
	LastLogin      *time.Time `json:"last_login,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// UserWithTenantsDTO utilisateur avec ses tenants
type UserWithTenantsDTO struct {
	UserResponseDTO
	Tenants []UserTenantDTO `json:"tenants"`
}

// UserTenantDTO informations tenant d'un utilisateur
type UserTenantDTO struct {
	TenantID   string     `json:"tenant_id"`
	TenantName string     `json:"tenant_name"`
	TenantCode string     `json:"tenant_code"`
	RoleID     string     `json:"role_id"`
	RoleName   string     `json:"role_name"`
	RoleLevel  int        `json:"role_level"`
	ScopeType  string     `json:"scope_type,omitempty"`
	ScopeID    string     `json:"scope_id,omitempty"`
	IsActive   bool       `json:"is_active"`
	ValidFrom  time.Time  `json:"valid_from"`
	ValidTo    *time.Time `json:"valid_to,omitempty"`
}

// ========================================
// TENANT DTOs
// ========================================

// CreateTenantDTO pour créer un établissement
type CreateTenantDTO struct {
	Name       string     `json:"name" binding:"required,min=3"`
	Code       string     `json:"code" binding:"required,min=2,max=50"`
	Type       TenantType `json:"type" binding:"required"`
	Address    string     `json:"address,omitempty"`
	City       string     `json:"city,omitempty"`
	PostalCode string     `json:"postal_code,omitempty"`
	Country    string     `json:"country,omitempty"`
	Phone      string     `json:"phone,omitempty"`
	Email      string     `json:"email,omitempty"`
}

// UpdateTenantDTO pour mettre à jour un établissement
type UpdateTenantDTO struct {
	Name       string        `json:"name,omitempty"`
	Status     *TenantStatus `json:"status,omitempty"`
	Address    string        `json:"address,omitempty"`
	City       string        `json:"city,omitempty"`
	PostalCode string        `json:"postal_code,omitempty"`
	Phone      string        `json:"phone,omitempty"`
	Email      string        `json:"email,omitempty"`
}

// TenantResponseDTO représente la réponse tenant
type TenantResponseDTO struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Code       string       `json:"code"`
	Type       TenantType   `json:"type"`
	Status     TenantStatus `json:"status"`
	Address    string       `json:"address,omitempty"`
	City       string       `json:"city,omitempty"`
	PostalCode string       `json:"postal_code,omitempty"`
	Country    string       `json:"country"`
	Phone      string       `json:"phone,omitempty"`
	Email      string       `json:"email,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// ========================================
// ROLE DTOs
// ========================================

// CreateRoleDTO pour créer un rôle
type CreateRoleDTO struct {
	Name           string    `json:"name" binding:"required,min=3"`
	Code           string    `json:"code" binding:"required,min=2"`
	Description    string    `json:"description,omitempty"`
	Level          RoleLevel `json:"level" binding:"required,min=1,max=8"`
	RequireMFA     bool      `json:"require_mfa"`
	MaxSessionTime int       `json:"max_session_time,omitempty"`
}

// AssignPermissionsDTO pour assigner des permissions à un rôle
type AssignPermissionsDTO struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1"`
}

// RoleResponseDTO représente la réponse rôle
type RoleResponseDTO struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Code           string          `json:"code"`
	Description    string          `json:"description"`
	Level          RoleLevel       `json:"level"`
	RequireMFA     bool            `json:"require_mfa"`
	MaxSessionTime int             `json:"max_session_time"`
	IsSystem       bool            `json:"is_system"`
	IsActive       bool            `json:"is_active"`
	Permissions    []PermissionDTO `json:"permissions,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// PermissionDTO représente une permission
type PermissionDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Scope       ScopeType `json:"scope"`
	Description string    `json:"description"`
}

// ========================================
// AUDIT DTOs
// ========================================

// AuditLogQueryDTO pour filtrer les logs d'audit
type AuditLogQueryDTO struct {
	UserID      *string      `form:"user_id"`
	TenantID    *string      `form:"tenant_id"`
	Action      *AuditAction `form:"action"`
	Resource    *string      `form:"resource"`
	Level       *AuditLevel  `form:"level"`
	Status      *string      `form:"status"`
	IsEmergency *bool        `form:"is_emergency"`
	StartDate   *time.Time   `form:"start_date"`
	EndDate     *time.Time   `form:"end_date"`
	Page        int          `form:"page,default=1"`
	PageSize    int          `form:"page_size,default=20"`
}

// AuditLogResponseDTO représente un log d'audit
type AuditLogResponseDTO struct {
	ID              string      `json:"id"`
	UserID          string      `json:"user_id"`
	Username        string      `json:"username"`
	TenantID        string      `json:"tenant_id"`
	Action          AuditAction `json:"action"`
	Resource        string      `json:"resource,omitempty"`
	ResourceID      string      `json:"resource_id,omitempty"`
	Level           AuditLevel  `json:"level"`
	Status          string      `json:"status"`
	Description     string      `json:"description"`
	IPAddress       string      `json:"ip_address,omitempty"`
	IsEmergency     bool        `json:"is_emergency"`
	EmergencyReason string      `json:"emergency_reason,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
}

// ========================================
// COMMON DTOs
// ========================================

// PaginationQueryDTO pour les requêtes paginées
type PaginationQueryDTO struct {
	Page     int    `form:"page,default=1" binding:"min=1"`
	PageSize int    `form:"page_size,default=20" binding:"min=1,max=100"`
	SortBy   string `form:"sort_by,default=created_at"`
	SortDesc bool   `form:"sort_desc,default=true"`
	Search   string `form:"search,omitempty"`
}

// ErrorResponseDTO représente une erreur
type ErrorResponseDTO struct {
	Error   string                 `json:"error"`
	Code    string                 `json:"code"`
	Message string                 `json:"message,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// SuccessResponseDTO représente une réponse de succès
type SuccessResponseDTO struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ========================================
// CONVERSION HELPERS
// ========================================

// ToUserResponse convertit un User en UserResponseDTO
func ToUserResponse(user *User) *UserResponseDTO {
	return &UserResponseDTO{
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
}

// ToTenantResponse convertit un Tenant en TenantResponseDTO
func ToTenantResponse(tenant *Tenant) *TenantResponseDTO {
	return &TenantResponseDTO{
		ID:         tenant.ID,
		Name:       tenant.Name,
		Code:       tenant.Code,
		Type:       tenant.Type,
		Status:     tenant.Status,
		Address:    tenant.Address,
		City:       tenant.City,
		PostalCode: tenant.PostalCode,
		Country:    tenant.Country,
		Phone:      tenant.Phone,
		Email:      tenant.Email,
		CreatedAt:  tenant.CreatedAt,
		UpdatedAt:  tenant.UpdatedAt,
	}
}

// ToRoleResponse convertit un Role en RoleResponseDTO
func ToRoleResponse(role *Role) *RoleResponseDTO {
	permissions := make([]PermissionDTO, len(role.Permissions))
	for i, perm := range role.Permissions {
		permissions[i] = PermissionDTO{
			ID:          perm.ID,
			Name:        perm.Name,
			Code:        perm.Code,
			Resource:    perm.Resource,
			Action:      perm.Action,
			Scope:       perm.Scope,
			Description: perm.Description,
		}
	}

	return &RoleResponseDTO{
		ID:             role.ID,
		Name:           role.Name,
		Code:           role.Code,
		Description:    role.Description,
		Level:          role.Level,
		RequireMFA:     role.RequireMFA,
		MaxSessionTime: role.MaxSessionTime,
		IsSystem:       role.IsSystem,
		IsActive:       role.IsActive,
		Permissions:    permissions,
		CreatedAt:      role.CreatedAt,
		UpdatedAt:      role.UpdatedAt,
	}
}

// ToAuditLogResponse convertit un AuditLog en AuditLogResponseDTO
func ToAuditLogResponse(log *AuditLog) *AuditLogResponseDTO {
	resp := &AuditLogResponseDTO{
		ID:          log.ID,
		UserID:      log.UserID,
		Username:    log.Username,
		TenantID:    log.TenantID,
		Action:      log.Action,
		Resource:    log.Resource,
		Level:       log.Level,
		Status:      log.Status,
		Description: log.Description,
		IPAddress:   log.IPAddress,
		IsEmergency: log.IsEmergency,
		CreatedAt:   log.CreatedAt,
	}

	if log.ResourceID != nil {
		resp.ResourceID = *log.ResourceID
	}
	if log.EmergencyReason != nil {
		resp.EmergencyReason = *log.EmergencyReason
	}

	return resp
}
