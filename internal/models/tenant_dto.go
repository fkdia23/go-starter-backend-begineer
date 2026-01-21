package models

import "time"

// ===================================
// DTOs pour les Tenants
// ===================================

// TenantResponseDTO DTO pour la réponse d'un tenant
type TenantResponseDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	Address     string    `json:"address,omitempty"`
	City        string    `json:"city"`
	Country     string    `json:"country"`
	Phone       string    `json:"phone,omitempty"`
	Email       string    `json:"email,omitempty"`
	Website     string    `json:"website,omitempty"`
	Logo        string    `json:"logo,omitempty"`
	MFARequired bool      `json:"mfa_required"`
	UsersCount  int       `json:"users_count,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TenantListDTO DTO simplifié pour les listes
type TenantListDTO struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Type       string    `json:"type"`
	Status     string    `json:"status"`
	City       string    `json:"city"`
	UsersCount int       `json:"users_count"`
	CreatedAt  time.Time `json:"created_at"`
}

// MyTenantDTO DTO pour les tenants d'un utilisateur
type MyTenantDTO struct {
	TenantID    string      `json:"tenant_id"`
	TenantName  string      `json:"tenant_name"`
	TenantCode  string      `json:"tenant_code"`
	TenantType  string      `json:"tenant_type"`
	Role        RoleListDTO `json:"role"`
	ScopeType   string      `json:"scope_type"`
	ScopeID     string      `json:"scope_id,omitempty"`
	ScopeName   string      `json:"scope_name,omitempty"`
	IsActive    bool        `json:"is_active"`
	AccessSince time.Time   `json:"access_since"`
	AccessUntil *time.Time  `json:"access_until,omitempty"`
}

// CreateTenantDTO DTO pour créer un tenant
type CreateTenantDTO struct {
	Name        string `json:"name" binding:"required,min=3,max=255"`
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Type        string `json:"type" binding:"required"`
	Address     string `json:"address"`
	City        string `json:"city" binding:"required"`
	Country     string `json:"country" binding:"required"`
	Phone       string `json:"phone"`
	Email       string `json:"email" binding:"omitempty,email"`
	Website     string `json:"website"`
	MFARequired bool   `json:"mfa_required"`
}

// UpdateTenantDTO DTO pour mettre à jour un tenant
type UpdateTenantDTO struct {
	Name        *string `json:"name" binding:"omitempty,min=3,max=255"`
	Status      *string `json:"status"`
	Address     *string `json:"address"`
	City        *string `json:"city"`
	Country     *string `json:"country"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email" binding:"omitempty,email"`
	Website     *string `json:"website"`
	Logo        *string `json:"logo"`
	MFARequired *bool   `json:"mfa_required"`
}

// ToTenantResponse convertit un Tenant en TenantResponseDTO
func ToTenantResponse(tenant *Tenant, usersCount int) *TenantResponseDTO {
	return &TenantResponseDTO{
		ID:          tenant.ID,
		Name:        tenant.Name,
		Code:        tenant.Code,
		Type:        string(tenant.Type),
		Status:      string(tenant.Status),
		Address:     tenant.Address,
		City:        tenant.City,
		Country:     tenant.Country,
		Phone:       tenant.Phone,
		Email:       tenant.Email,
		Website:     tenant.Website,
		Logo:        tenant.Logo,
		MFARequired: tenant.MFARequired,
		UsersCount:  usersCount,
		CreatedAt:   tenant.CreatedAt,
		UpdatedAt:   tenant.UpdatedAt,
	}
}

// ToTenantListDTO convertit un Tenant en TenantListDTO
func ToTenantListDTO(tenant *Tenant, usersCount int) *TenantListDTO {
	return &TenantListDTO{
		ID:         tenant.ID,
		Name:       tenant.Name,
		Code:       tenant.Code,
		Type:       string(tenant.Type),
		Status:     string(tenant.Status),
		City:       tenant.City,
		UsersCount: usersCount,
		CreatedAt:  tenant.CreatedAt,
	}
}
