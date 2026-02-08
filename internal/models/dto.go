package models

import "time"

// ========================================
// AUTH DTOs
// ========================================

// LoginDTO représente les données de connexion
type LoginDTO struct {
	Email    string `json:"email" binding:"required,email" example:"dr.dupont@hospital.fr"`
	Password string `json:"password" binding:"required,min=6" example:"Medecin@2024!"`
	TenantID string `json:"tenant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
}

// RegisterDTO représente les données d'inscription
type RegisterDTO struct {
	Email       string `json:"email" binding:"required,email" example:"nouveau@hospital.fr"`
	Password    string `json:"password" binding:"required,min=8" example:"SecurePass@2024!"`
	FirstName   string `json:"first_name" binding:"required,min=2" example:"Marie"`
	LastName    string `json:"last_name" binding:"required,min=2" example:"Durand"`
	PhoneNumber string `json:"phone_number,omitempty" example:"+33612345678"`
	NationalID  string `json:"national_id,omitempty" example:"1234567890123"`
	Specialty   string `json:"specialty,omitempty" example:"Cardiologie"`
}

// SelectTenantDTO pour la sélection de tenant
type SelectTenantDTO struct {
	Email    string `json:"email" binding:"required,email" example:"dr.bernard@health-group.fr"`
	TenantID string `json:"tenant_id" binding:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
}

// RefreshTokenDTO pour le renouvellement de token
type RefreshTokenDTO struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// ChangePasswordDTO pour le changement de mot de passe
type ChangePasswordDTO struct {
	OldPassword string `json:"old_password" binding:"required" example:"OldPass@2024!"`
	NewPassword string `json:"new_password" binding:"required,min=8" example:"NewPass@2024!"`
}

// VerifyMFADTO pour la vérification MFA
type VerifyMFADTO struct {
	MFAToken string `json:"mfa_token" binding:"required" example:"temp_mfa_token_abc123"`
	Code     string `json:"code" binding:"required,len=6" example:"123456"`
}

// ========================================
// USER DTOs
// ========================================

// CreateUserDTO pour créer un utilisateur
type CreateUserDTO struct {
	Email          string `json:"email" binding:"required,email" example:"nouvel.infirmier@hospital.fr"`
	Password       string `json:"password" binding:"required,min=8" example:"Infirmier@2024!"`
	FirstName      string `json:"first_name" binding:"required,min=2" example:"Sophie"`
	LastName       string `json:"last_name" binding:"required,min=2" example:"Moreau"`
	PhoneNumber    string `json:"phone_number,omitempty" example:"+33612345678"`
	NationalID     string `json:"national_id,omitempty" example:"ADELI999888"`
	ProfessionalID string `json:"professional_id,omitempty" example:"RPPS123456"`
	Specialty      string `json:"specialty,omitempty" example:"Soins Généraux"`
}

// UpdateUserDTO pour mettre à jour un utilisateur
type UpdateUserDTO struct {
	FirstName      string  `json:"first_name,omitempty" example:"Sophie"`
	LastName       string  `json:"last_name,omitempty" example:"Moreau-Dupont"`
	PhoneNumber    string  `json:"phone_number,omitempty" example:"+33612345678"`
	NationalID     string  `json:"national_id,omitempty" example:"ADELI999888"`
	ProfessionalID string  `json:"professional_id,omitempty" example:"RPPS123456"`
	Specialty      string  `json:"specialty,omitempty" example:"Soins Intensifs"`
	Status         *string `json:"status,omitempty" example:"ACTIVE" enums:"ACTIVE,INACTIVE,SUSPENDED,LOCKED"`
	MFAEnabled     *bool   `json:"mfa_enabled,omitempty" example:"true"`
}

// AssignRoleDTO pour assigner un rôle à un utilisateur
type AssignRoleDTO struct {
	TenantID  string     `json:"tenant_id" binding:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	RoleID    string     `json:"role_id" binding:"required,uuid" example:"770e8400-e29b-41d4-a716-446655440002"`
	ScopeType *ScopeType `json:"scope_type,omitempty" example:"SERVICE" enums:"SELF,PATIENT,SERVICE,POLE,HOSPITAL,GROUP,SYSTEM"`
	ScopeID   *string    `json:"scope_id,omitempty" example:"880e8400-e29b-41d4-a716-446655440003"`
	ValidFrom *time.Time `json:"valid_from,omitempty" example:"2026-02-06T00:00:00Z"`
	ValidTo   *time.Time `json:"valid_to,omitempty" example:"2026-12-31T23:59:59Z"`
	Reason    string     `json:"reason,omitempty" example:"Affectation au service Cardiologie"`
}

// RevokeRoleDTO pour révoquer un rôle
type RevokeRoleDTO struct {
	TenantID string `json:"tenant_id" binding:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	RoleID   string `json:"role_id" binding:"required,uuid" example:"770e8400-e29b-41d4-a716-446655440002"`
	Reason   string `json:"reason,omitempty" example:"Fin de contrat"`
}

// UserResponseDTO représente la réponse utilisateur
type UserResponseDTO struct {
	ID             string     `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Email          string     `json:"email" example:"dr.dupont@hospital.fr"`
	Username       string     `json:"username,omitempty" example:"dr.dupont"`
	FirstName      string     `json:"first_name" example:"Jean"`
	LastName       string     `json:"last_name" example:"Dupont"`
	FullName       string     `json:"full_name" example:"Jean Dupont"`
	PhoneNumber    string     `json:"phone_number,omitempty" example:"+33612345678"`
	NationalID     string     `json:"national_id,omitempty" example:"RPPS123456"`
	ProfessionalID string     `json:"professional_id,omitempty" example:"RPPS123456"`
	Specialty      string     `json:"specialty,omitempty" example:"Cardiologie"`
	Status         string     `json:"status" example:"ACTIVE" enums:"ACTIVE,INACTIVE,SUSPENDED,LOCKED"`
	EmailVerified  bool       `json:"email_verified" example:"true"`
	MFAEnabled     bool       `json:"mfa_enabled" example:"false"`
	LastLogin      *time.Time `json:"last_login,omitempty" example:"2026-02-06T14:30:00Z"`
	CreatedAt      time.Time  `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt      time.Time  `json:"updated_at" example:"2026-02-06T10:00:00Z"`
}

// UserWithTenantsDTO utilisateur avec ses tenants
type UserWithTenantsDTO struct {
	UserResponseDTO
	Tenants []UserTenantDTO `json:"tenants"`
}

// UserTenantDTO informations tenant d'un utilisateur
type UserTenantDTO struct {
	TenantID   string     `json:"tenant_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	TenantName string     `json:"tenant_name" example:"Hôpital Universitaire de Paris"`
	TenantCode string     `json:"tenant_code" example:"HUP"`
	RoleID     string     `json:"role_id" example:"770e8400-e29b-41d4-a716-446655440002"`
	RoleName   string     `json:"role_name" example:"Médecin"`
	RoleLevel  int        `json:"role_level" example:"4"`
	ScopeType  string     `json:"scope_type,omitempty" example:"SERVICE"`
	ScopeID    string     `json:"scope_id,omitempty" example:"880e8400-e29b-41d4-a716-446655440003"`
	IsActive   bool       `json:"is_active" example:"true"`
	ValidFrom  time.Time  `json:"valid_from" example:"2026-01-01T00:00:00Z"`
	ValidTo    *time.Time `json:"valid_to,omitempty" example:"2026-12-31T23:59:59Z"`
}

// ========================================
// TENANT DTOs
// ========================================

// CreateTenantDTO pour créer un établissement
type CreateTenantDTO struct {
	Name       string     `json:"name" binding:"required,min=3" example:"Hôpital Central"`
	Code       string     `json:"code" binding:"required,min=2,max=50" example:"HC"`
	Type       TenantType `json:"type" binding:"required" example:"HOSPITAL" enums:"HOSPITAL,CLINIC,LABORATORY,PHARMACY"`
	Address    string     `json:"address,omitempty" example:"123 Rue de la Santé"`
	City       string     `json:"city,omitempty" example:"Paris"`
	PostalCode string     `json:"postal_code,omitempty" example:"75014"`
	Country    string     `json:"country,omitempty" example:"France"`
	Phone      string     `json:"phone,omitempty" example:"+33140123456"`
	Email      string     `json:"email,omitempty" example:"contact@hospital-central.fr"`
}

// UpdateTenantDTO pour mettre à jour un établissement
type UpdateTenantDTO struct {
	Name       string        `json:"name,omitempty" example:"Hôpital Central Rénové"`
	Status     *TenantStatus `json:"status,omitempty" example:"ACTIVE" enums:"ACTIVE,SUSPENDED,INACTIVE"`
	Address    string        `json:"address,omitempty" example:"123 Rue de la Santé"`
	City       string        `json:"city,omitempty" example:"Paris"`
	PostalCode string        `json:"postal_code,omitempty" example:"75014"`
	Phone      string        `json:"phone,omitempty" example:"+33140123456"`
	Email      string        `json:"email,omitempty" example:"contact@hospital-central.fr"`
}

// TenantResponseDTO représente la réponse tenant
type TenantResponseDTO struct {
	ID         string       `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name       string       `json:"name" example:"Hôpital Universitaire de Paris"`
	Code       string       `json:"code" example:"HUP"`
	Type       TenantType   `json:"type" example:"HOSPITAL"`
	Status     TenantStatus `json:"status" example:"ACTIVE"`
	Address    string       `json:"address,omitempty" example:"123 Rue de la Santé"`
	City       string       `json:"city,omitempty" example:"Paris"`
	PostalCode string       `json:"postal_code,omitempty" example:"75014"`
	Country    string       `json:"country" example:"France"`
	Phone      string       `json:"phone,omitempty" example:"+33140123456"`
	Email      string       `json:"email,omitempty" example:"contact@hup.fr"`
	CreatedAt  time.Time    `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt  time.Time    `json:"updated_at" example:"2026-02-06T10:00:00Z"`
}

// ========================================
// ROLE DTOs
// ========================================

// CreateRoleDTO pour créer un rôle
type CreateRoleDTO struct {
	Name           string    `json:"name" binding:"required,min=3" example:"Médecin Spécialiste"`
	Code           string    `json:"code" binding:"required,min=2" example:"MEDECIN_SPECIALISTE"`
	Description    string    `json:"description,omitempty" example:"Médecin avec spécialisation en cardiologie"`
	Level          RoleLevel `json:"level" binding:"required,min=1,max=8" example:"4"`
	RequireMFA     bool      `json:"require_mfa" example:"true"`
	MaxSessionTime int       `json:"max_session_time,omitempty" example:"3600"`
}

// AssignPermissionsDTO pour assigner des permissions à un rôle
type AssignPermissionsDTO struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1" example:"550e8400-e29b-41d4-a716-446655440000,660e8400-e29b-41d4-a716-446655440001"`
}

// RoleResponseDTO représente la réponse rôle
type RoleResponseDTO struct {
	ID             string          `json:"id" example:"770e8400-e29b-41d4-a716-446655440002"`
	Name           string          `json:"name" example:"Médecin"`
	Code           string          `json:"code" example:"MEDECIN"`
	Description    string          `json:"description" example:"Médecin praticien"`
	Level          RoleLevel       `json:"level" example:"4"`
	RequireMFA     bool            `json:"require_mfa" example:"true"`
	MaxSessionTime int             `json:"max_session_time" example:"1800"`
	IsSystem       bool            `json:"is_system" example:"true"`
	IsActive       bool            `json:"is_active" example:"true"`
	Permissions    []PermissionDTO `json:"permissions,omitempty"`
	CreatedAt      time.Time       `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt      time.Time       `json:"updated_at" example:"2026-02-06T10:00:00Z"`
}

// PermissionDTO représente une permission
type PermissionDTO struct {
	ID          string    `json:"id" example:"880e8400-e29b-41d4-a716-446655440003"`
	Name        string    `json:"name" example:"Lire les patients du service"`
	Code        string    `json:"code" example:"read:patient:service"`
	Resource    string    `json:"resource" example:"patient"`
	Action      string    `json:"action" example:"read"`
	Scope       ScopeType `json:"scope" example:"SERVICE"`
	Description string    `json:"description" example:"Permet de lire les données des patients du service"`
}

// ========================================
// AUDIT DTOs
// ========================================

// AuditLogQueryDTO pour filtrer les logs d'audit
type AuditLogQueryDTO struct {
	UserID      *string      `form:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	TenantID    *string      `form:"tenant_id" example:"660e8400-e29b-41d4-a716-446655440001"`
	Action      *AuditAction `form:"action" example:"LOGIN"`
	Resource    *string      `form:"resource" example:"auth"`
	Level       *AuditLevel  `form:"level" example:"INFO"`
	Status      *string      `form:"status" example:"SUCCESS"`
	IsEmergency *bool        `form:"is_emergency" example:"false"`
	StartDate   *time.Time   `form:"start_date" example:"2026-02-01T00:00:00Z"`
	EndDate     *time.Time   `form:"end_date" example:"2026-02-06T23:59:59Z"`
	Page        int          `form:"page,default=1" example:"1"`
	PageSize    int          `form:"page_size,default=20" example:"20"`
}

// AuditLogResponseDTO représente un log d'audit
type AuditLogResponseDTO struct {
	ID              string      `json:"id" example:"990e8400-e29b-41d4-a716-446655440004"`
	UserID          string      `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Username        string      `json:"username" example:"dr.dupont@hospital.fr"`
	TenantID        string      `json:"tenant_id" example:"660e8400-e29b-41d4-a716-446655440001"`
	Action          AuditAction `json:"action" example:"LOGIN"`
	Resource        string      `json:"resource,omitempty" example:"auth"`
	ResourceID      string      `json:"resource_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	Level           AuditLevel  `json:"level" example:"INFO"`
	Status          string      `json:"status" example:"SUCCESS"`
	Description     string      `json:"description" example:"LOGIN for user dr.dupont@hospital.fr"`
	IPAddress       string      `json:"ip_address,omitempty" example:"192.168.1.100"`
	IsEmergency     bool        `json:"is_emergency" example:"false"`
	EmergencyReason string      `json:"emergency_reason,omitempty" example:"Urgence vitale - arrêt cardiaque"`
	CreatedAt       time.Time   `json:"created_at" example:"2026-02-06T14:30:00Z"`
}

// ========================================
// COMMON DTOs
// ========================================

// PaginationQueryDTO pour les requêtes paginées
type PaginationQueryDTO struct {
	Page     int    `form:"page,default=1" binding:"min=1" example:"1"`
	PageSize int    `form:"page_size,default=20" binding:"min=1,max=100" example:"20"`
	SortBy   string `form:"sort_by,default=created_at" example:"created_at"`
	SortDesc bool   `form:"sort_desc,default=true" example:"true"`
	Search   string `form:"search,omitempty" example:"dupont"`
}

// ErrorResponseDTO représente une erreur
type ErrorResponseDTO struct {
	Error   string                 `json:"error" example:"invalid credentials"`
	Code    string                 `json:"code" example:"INVALID_CREDENTIALS"`
	Message string                 `json:"message,omitempty" example:"Email ou mot de passe incorrect"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// SuccessResponseDTO représente une réponse de succès
type SuccessResponseDTO struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Operation completed successfully"`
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
