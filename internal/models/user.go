package models

import (
	"time"

	"gorm.io/gorm"
)

// UserStatus définit le statut d'un utilisateur
type UserStatus string

const (
	UserStatusActive    UserStatus = "ACTIVE"
	UserStatusInactive  UserStatus = "INACTIVE"
	UserStatusSuspended UserStatus = "SUSPENDED"
	UserStatusLocked    UserStatus = "LOCKED"
)

// User représente un utilisateur du système (identité globale)
type User struct {
	ID       string `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Email    string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Username string `gorm:"type:varchar(100);uniqueIndex" json:"username,omitempty"`
	Password string `gorm:"type:varchar(255);not null" json:"-"` // Hash bcrypt

	// Informations personnelles
	FirstName   string `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName    string `gorm:"type:varchar(100);not null" json:"last_name"`
	PhoneNumber string `gorm:"type:varchar(20)" json:"phone_number,omitempty"`

	// Identifiants professionnels
	NationalID     string `gorm:"type:varchar(50);uniqueIndex" json:"national_id,omitempty"` // RPPS, ADELI, etc.
	ProfessionalID string `gorm:"type:varchar(50)" json:"professional_id,omitempty"`
	Specialty      string `gorm:"type:varchar(100)" json:"specialty,omitempty"`

	// Statut et sécurité
	Status          UserStatus `gorm:"type:varchar(50);not null;default:'ACTIVE'" json:"status"`
	EmailVerified   bool       `gorm:"default:false" json:"email_verified"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`

	// MFA
	MFAEnabled     bool      `gorm:"default:false" json:"mfa_enabled"`
	MFASecret      string    `gorm:"type:varchar(255)" json:"-"`
	MFABackupCodes JSONArray `gorm:"type:jsonb" json:"-"`

	// Sécurité du compte
	FailedLoginAttempts int        `gorm:"default:0" json:"-"`
	LastFailedLogin     *time.Time `json:"-"`
	LockedUntil         *time.Time `json:"-"`
	LastLogin           *time.Time `json:"last_login,omitempty"`
	LastPasswordChange  *time.Time `json:"-"`
	PasswordExpiresAt   *time.Time `json:"-"`

	// Métadonnées
	Locale   string  `gorm:"type:varchar(10);default:'fr-FR'" json:"locale"`
	Timezone string  `gorm:"type:varchar(50);default:'Europe/Paris'" json:"timezone"`
	Avatar   string  `gorm:"type:text" json:"avatar,omitempty"`
	Metadata JSONMap `gorm:"type:jsonb" json:"metadata,omitempty"`

	// Timestamps
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	UserTenantRoles []UserTenantRole `gorm:"foreignKey:UserID" json:"tenant_roles,omitempty"`
	AuditLogs       []AuditLog       `gorm:"foreignKey:UserID" json:"-"`
}

// JSONMap est un alias pour les données JSON dynamiques
type JSONMap map[string]interface{}

// JSONArray est un alias pour les tableaux JSON
type JSONArray []interface{}

// TableName spécifie le nom de la table
func (User) TableName() string {
	return "users"
}

// FullName retourne le nom complet de l'utilisateur
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// IsLocked vérifie si le compte est verrouillé
func (u *User) IsLocked() bool {
	if u.Status == UserStatusLocked {
		return true
	}
	if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
		return true
	}
	return false
}

// NeedsMFA vérifie si l'utilisateur doit utiliser MFA
func (u *User) NeedsMFA() bool {
	return u.MFAEnabled
}

// CanLogin vérifie si l'utilisateur peut se connecter
func (u *User) CanLogin() bool {
	return u.Status == UserStatusActive && !u.IsLocked() && u.EmailVerified
}

// IncrementFailedAttempts incrémente le compteur d'échecs de connexion
func (u *User) IncrementFailedAttempts() {
	u.FailedLoginAttempts++
	now := time.Now()
	u.LastFailedLogin = &now

	// Verrouiller après 5 tentatives échouées
	if u.FailedLoginAttempts >= 5 {
		lockUntil := now.Add(30 * time.Minute)
		u.LockedUntil = &lockUntil
		u.Status = UserStatusLocked
	}
}

// ResetFailedAttempts réinitialise le compteur d'échecs
func (u *User) ResetFailedAttempts() {
	u.FailedLoginAttempts = 0
	u.LastFailedLogin = nil
	if u.Status == UserStatusLocked {
		u.Status = UserStatusActive
	}
	u.LockedUntil = nil
}

// UpdateLastLogin met à jour la date de dernière connexion
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLogin = &now
	u.ResetFailedAttempts()
}

// IsPasswordExpired vérifie si le mot de passe a expiré
func (u *User) IsPasswordExpired() bool {
	if u.PasswordExpiresAt == nil {
		return false
	}
	return u.PasswordExpiresAt.Before(time.Now())
}

// BeforeCreate hook
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	if u.Locale == "" {
		u.Locale = "fr-FR"
	}
	if u.Timezone == "" {
		u.Timezone = "Europe/Paris"
	}
	return nil
}

// GetActiveTenants retourne les tenants actifs de l'utilisateur
func (u *User) GetActiveTenants(db *gorm.DB) ([]Tenant, error) {
	var tenants []Tenant

	err := db.Table("tenants").
		Joins("INNER JOIN user_tenant_roles ON user_tenant_roles.tenant_id = tenants.id").
		Where("user_tenant_roles.user_id = ?", u.ID).
		Where("user_tenant_roles.is_active = ?", true).
		Where("user_tenant_roles.valid_from <= ?", time.Now()).
		Where("user_tenant_roles.valid_to IS NULL OR user_tenant_roles.valid_to > ?", time.Now()).
		Distinct().
		Find(&tenants).Error

	return tenants, err
}

// HasAccessToTenant vérifie si l'utilisateur a accès à un tenant
func (u *User) HasAccessToTenant(db *gorm.DB, tenantID string) (bool, error) {
	var count int64

	err := db.Model(&UserTenantRole{}).
		Where("user_id = ?", u.ID).
		Where("tenant_id = ?", tenantID).
		Where("is_active = ?", true).
		Where("valid_from <= ?", time.Now()).
		Where("valid_to IS NULL OR valid_to > ?", time.Now()).
		Count(&count).Error

	return count > 0, err
}
