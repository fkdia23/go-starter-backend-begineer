package models

import (
	"time"

	"gorm.io/gorm"
)

// RoleLevel définit le niveau hiérarchique du rôle
type RoleLevel int

const (
	RoleLevelPatient RoleLevel = iota + 1
	RoleLevelInterne
	RoleLevelInfirmier
	RoleLevelMedecin
	RoleLevelChefService
	RoleLevelDirecteur
	RoleLevelSuperDirecteur
	RoleLevelAdmin
)

// Role représente un rôle dans le système RBAC
type Role struct {
	ID          string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"name"`
	Code        string    `gorm:"type:varchar(50);not null;uniqueIndex" json:"code"`
	Description string    `gorm:"type:text" json:"description"`
	Level       RoleLevel `gorm:"type:int;not null" json:"level"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"` // Rôles système non modifiables
	IsActive    bool      `gorm:"default:true" json:"is_active"`

	// Paramètres de sécurité
	RequireMFA     bool `gorm:"default:false" json:"require_mfa"`
	MaxSessionTime int  `gorm:"default:1800" json:"max_session_time"` // en secondes

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Permissions     []Permission     `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	UserTenantRoles []UserTenantRole `gorm:"foreignKey:RoleID" json:"-"`
}

// Permission représente une permission granulaire
type Permission struct {
	ID          string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"name"`
	Code        string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"code"` // Ex: read:patient:self
	Resource    string    `gorm:"type:varchar(50);not null;index" json:"resource"`    // Ex: patient, dossier, prescription
	Action      string    `gorm:"type:varchar(50);not null" json:"action"`            // Ex: read, write, delete, manage
	Scope       ScopeType `gorm:"type:varchar(50);not null" json:"scope"`             // Ex: SELF, SERVICE, HOSPITAL
	Description string    `gorm:"type:text" json:"description"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Roles []Role `gorm:"many2many:role_permissions;" json:"-"`
}

// RolePermission est la table pivot entre Role et Permission
type RolePermission struct {
	RoleID       string    `gorm:"type:uuid;primaryKey" json:"role_id"`
	PermissionID string    `gorm:"type:uuid;primaryKey" json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// ScopeType définit la portée d'une permission
type ScopeType string

const (
	ScopeSelf     ScopeType = "SELF"     // Données personnelles uniquement
	ScopePatient  ScopeType = "PATIENT"  // Un patient spécifique
	ScopeService  ScopeType = "SERVICE"  // Service médical
	ScopePole     ScopeType = "POLE"     // Pôle médical
	ScopeHospital ScopeType = "HOSPITAL" // Établissement entier
	ScopeGroup    ScopeType = "GROUP"    // Groupe d'établissements
	ScopeSystem   ScopeType = "SYSTEM"   // Plateforme entière
)

// TableName spécifie les noms des tables
func (Role) TableName() string {
	return "roles"
}

func (Permission) TableName() string {
	return "permissions"
}

func (RolePermission) TableName() string {
	return "role_permissions"
}

// HasPermission vérifie si un rôle a une permission spécifique
func (r *Role) HasPermission(permissionCode string) bool {
	for _, p := range r.Permissions {
		if p.Code == permissionCode {
			return true
		}
	}
	return false
}

// IsHigherThan vérifie si un rôle a un niveau supérieur à un autre
func (r *Role) IsHigherThan(other *Role) bool {
	return r.Level > other.Level
}

// CanAccessScope vérifie si une permission permet l'accès à un scope donné
func (p *Permission) CanAccessScope(requestedScope ScopeType) bool {
	scopeHierarchy := map[ScopeType]int{
		ScopeSelf:     1,
		ScopePatient:  2,
		ScopeService:  3,
		ScopePole:     4,
		ScopeHospital: 5,
		ScopeGroup:    6,
		ScopeSystem:   7,
	}

	permLevel, permExists := scopeHierarchy[p.Scope]
	reqLevel, reqExists := scopeHierarchy[requestedScope]

	if !permExists || !reqExists {
		return false
	}

	return permLevel >= reqLevel
}

// BeforeCreate hook pour validation
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	// Les rôles médicaux requièrent MFA par défaut
	if r.Level >= RoleLevelMedecin && !r.RequireMFA {
		r.RequireMFA = true
	}
	return nil
}
