package models

import (
	"time"

	"gorm.io/gorm"
)

// TenantType définit le type d'établissement
type TenantType string

const (
	TenantTypeHospital TenantType = "HOSPITAL"
	TenantTypeClinic   TenantType = "CLINIC"
	TenantTypeLab      TenantType = "LABORATORY"
	TenantTypePharmacy TenantType = "PHARMACY"
)

// TenantStatus définit le statut du tenant
type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "ACTIVE"
	TenantStatusSuspended TenantStatus = "SUSPENDED"
	TenantStatusInactive  TenantStatus = "INACTIVE"
)

// Tenant représente un établissement de santé (hôpital, clinique)
type Tenant struct {
	ID     string       `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name   string       `gorm:"type:varchar(255);not null;uniqueIndex" json:"name"`
	Code   string       `gorm:"type:varchar(50);not null;uniqueIndex" json:"code"` // Code unique (ex: HOSP_A)
	Type   TenantType   `gorm:"type:varchar(50);not null" json:"type"`
	Status TenantStatus `gorm:"type:varchar(50);not null;default:'ACTIVE'" json:"status"`

	// Informations de l'établissement
	Address    string `gorm:"type:text" json:"address"`
	City       string `gorm:"type:varchar(100)" json:"city"`
	PostalCode string `gorm:"type:varchar(20)" json:"postal_code"`
	Country    string `gorm:"type:varchar(100);default:'France'" json:"country"`
	Phone      string `gorm:"type:varchar(20)" json:"phone"`
	Email      string `gorm:"type:varchar(255)" json:"email"`

	// Paramètres de sécurité
	MFARequired        bool `gorm:"default:true" json:"mfa_required"`
	SessionTimeout     int  `gorm:"default:1800" json:"session_timeout"` // 30 minutes en secondes
	MaxFailedAttempts  int  `gorm:"default:5" json:"max_failed_attempts"`
	PasswordExpireDays int  `gorm:"default:90" json:"password_expire_days"`

	// Métadonnées
	Metadata JSONMap `gorm:"type:jsonb" json:"metadata"`
	Settings JSONMap `gorm:"type:jsonb" json:"settings"`

	// Timestamps
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	UserTenantRoles []UserTenantRole `gorm:"foreignKey:TenantID" json:"-"`
	Services        []Service        `gorm:"foreignKey:TenantID" json:"-"`
	Poles           []Pole           `gorm:"foreignKey:TenantID" json:"-"`
}

// Service représente un service médical (Cardiologie, Urgences, etc.)
type Service struct {
	ID          string  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    string  `gorm:"type:uuid;not null;index:idx_tenant_service" json:"tenant_id"`
	PoleID      *string `gorm:"type:uuid;index" json:"pole_id,omitempty"`
	Name        string  `gorm:"type:varchar(255);not null" json:"name"`
	Code        string  `gorm:"type:varchar(50);not null" json:"code"`
	Description string  `gorm:"type:text" json:"description"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Tenant Tenant `gorm:"foreignKey:TenantID" json:"-"`
	Pole   *Pole  `gorm:"foreignKey:PoleID" json:"pole,omitempty"`
}

// Pole représente un pôle médical (regroupement de services)
type Pole struct {
	ID          string `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    string `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Code        string `gorm:"type:varchar(50);not null" json:"code"`
	Description string `gorm:"type:text" json:"description"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Tenant   Tenant    `gorm:"foreignKey:TenantID" json:"-"`
	Services []Service `gorm:"foreignKey:PoleID" json:"services,omitempty"`
}

// TableName spécifie le nom de la table
func (Tenant) TableName() string {
	return "tenants"
}

func (Service) TableName() string {
	return "services"
}

func (Pole) TableName() string {
	return "poles"
}

// BeforeCreate hook pour validation
func (t *Tenant) BeforeCreate(tx *gorm.DB) error {
	if t.Status == "" {
		t.Status = TenantStatusActive
	}
	if t.MFARequired == false {
		t.MFARequired = true // MFA obligatoire par défaut
	}
	return nil
}
