package rbac

import (
	"context"
	"errors"
	"time"

	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"

	"gorm.io/gorm"
)

// PolicyEngine moteur de politiques ABAC (Attribute-Based Access Control)
type PolicyEngine struct {
	db                *gorm.DB
	permissionChecker *PermissionChecker
}

// NewPolicyEngine crée un nouveau moteur de politiques
func NewPolicyEngine(db *gorm.DB) *PolicyEngine {
	return &PolicyEngine{
		db:                db,
		permissionChecker: NewPermissionChecker(db),
	}
}

// PolicyContext contient le contexte d'évaluation d'une politique
type PolicyContext struct {
	UserID       string
	TenantID     string
	RoleID       string
	ResourceType string
	ResourceID   string
	Action       string
	Timestamp    time.Time
	IPAddress    string
	IsEmergency  bool
	Attributes   map[string]interface{}
}

// Policy représente une politique d'accès
type Policy interface {
	Evaluate(ctx *PolicyContext) (bool, error)
	Name() string
}

// MedicalRecordAccessPolicy politique d'accès aux dossiers médicaux
type MedicalRecordAccessPolicy struct {
	db *gorm.DB
}

func NewMedicalRecordAccessPolicy(db *gorm.DB) *MedicalRecordAccessPolicy {
	return &MedicalRecordAccessPolicy{db: db}
}

func (p *MedicalRecordAccessPolicy) Name() string {
	return "MedicalRecordAccess"
}

func (p *MedicalRecordAccessPolicy) Evaluate(ctx *PolicyContext) (bool, error) {
	// Règle : Un médecin peut accéder au dossier si :
	// 1. Il est le médecin référent du patient
	// 2. OU il est dans le même service que le patient
	// 3. OU il est en garde active
	// 4. OU c'est un accès d'urgence (break-glass)

	if ctx.IsEmergency {
		// Accès d'urgence toujours autorisé (mais tracé)
		return true, nil
	}

	// Vérifier si médecin référent
	isReferent, err := p.isReferringPhysician(ctx.UserID, ctx.ResourceID)
	if err == nil && isReferent {
		return true, nil
	}

	// Vérifier si même service
	sameService, err := p.isSameService(ctx.UserID, ctx.ResourceID, ctx.TenantID)
	if err == nil && sameService {
		return true, nil
	}

	// Vérifier si en garde
	onDuty, err := p.isOnDuty(ctx.UserID, ctx.TenantID, ctx.Timestamp)
	if err == nil && onDuty {
		return true, nil
	}

	return false, nil
}

func (p *MedicalRecordAccessPolicy) isReferringPhysician(userID, patientID string) (bool, error) {
	// Logique à implémenter selon votre modèle patient
	// Exemple simplifié :
	var count int64
	err := p.db.Table("patient_physicians").
		Where("physician_id = ?", userID).
		Where("patient_id = ?", patientID).
		Where("is_referring = ?", true).
		Count(&count).Error

	return count > 0, err
}

func (p *MedicalRecordAccessPolicy) isSameService(userID, patientID, tenantID string) (bool, error) {
	// Vérifier si l'utilisateur et le patient sont dans le même service
	var userService, patientService string

	// Récupérer le service de l'utilisateur
	err := p.db.Table("user_tenant_roles").
		Select("scope_id").
		Where("user_id = ?", userID).
		Where("tenant_id = ?", tenantID).
		Where("scope_type = ?", models.ScopeService).
		Where("is_active = ?", true).
		Limit(1).
		Scan(&userService).Error

	if err != nil {
		return false, err
	}

	// Récupérer le service du patient
	err = p.db.Table("patients").
		Select("service_id").
		Where("id = ?", patientID).
		Limit(1).
		Scan(&patientService).Error

	if err != nil {
		return false, err
	}

	return userService == patientService, nil
}

func (p *MedicalRecordAccessPolicy) isOnDuty(userID, tenantID string, at time.Time) (bool, error) {
	// Vérifier si l'utilisateur est en garde
	var count int64
	err := p.db.Table("duty_schedules").
		Where("user_id = ?", userID).
		Where("tenant_id = ?", tenantID).
		Where("start_time <= ?", at).
		Where("end_time >= ?", at).
		Where("is_active = ?", true).
		Count(&count).Error

	return count > 0, err
}

// TimeBasedAccessPolicy politique d'accès basée sur le temps
type TimeBasedAccessPolicy struct {
	AllowedHours []int // Heures autorisées (0-23)
	AllowedDays  []time.Weekday
}

func (p *TimeBasedAccessPolicy) Name() string {
	return "TimeBasedAccess"
}

func (p *TimeBasedAccessPolicy) Evaluate(ctx *PolicyContext) (bool, error) {
	// Accès d'urgence ignore les restrictions horaires
	if ctx.IsEmergency {
		return true, nil
	}

	// Vérifier l'heure
	if len(p.AllowedHours) > 0 {
		hour := ctx.Timestamp.Hour()
		allowed := false
		for _, h := range p.AllowedHours {
			if h == hour {
				allowed = true
				break
			}
		}
		if !allowed {
			return false, nil
		}
	}

	// Vérifier le jour
	if len(p.AllowedDays) > 0 {
		day := ctx.Timestamp.Weekday()
		allowed := false
		for _, d := range p.AllowedDays {
			if d == day {
				allowed = true
				break
			}
		}
		if !allowed {
			return false, nil
		}
	}

	return true, nil
}

// LocationBasedAccessPolicy politique d'accès basée sur la localisation
type LocationBasedAccessPolicy struct {
	AllowedIPs      []string
	AllowedNetworks []string
}

func (p *LocationBasedAccessPolicy) Name() string {
	return "LocationBasedAccess"
}

func (p *LocationBasedAccessPolicy) Evaluate(ctx *PolicyContext) (bool, error) {
	// Accès d'urgence ignore les restrictions de localisation
	if ctx.IsEmergency {
		return true, nil
	}

	if len(p.AllowedIPs) == 0 && len(p.AllowedNetworks) == 0 {
		return true, nil
	}

	// Vérifier l'IP
	for _, ip := range p.AllowedIPs {
		if ip == ctx.IPAddress {
			return true, nil
		}
	}

	// Vérifier les réseaux (simplifié)
	// TODO: Implémenter la vérification CIDR

	return false, nil
}

// Evaluate évalue toutes les politiques applicables
func (pe *PolicyEngine) Evaluate(ctx *PolicyContext, policies []Policy) error {
	for _, policy := range policies {
		allowed, err := policy.Evaluate(ctx)
		if err != nil {
			return err
		}

		if !allowed {
			return errors.New("access denied by policy: " + policy.Name())
		}
	}

	return nil
}

// EvaluateAccess évalue l'accès complet (RBAC + ABAC)
func (pe *PolicyEngine) EvaluateAccess(claims *utils.JWTClaims, req *PermissionRequest, policies []Policy) error {
	// 1. Vérifier les permissions RBAC
	err := pe.permissionChecker.CheckWithClaims(claims, req)
	if err != nil {
		return err
	}

	// 2. Évaluer les politiques ABAC
	policyCtx := &PolicyContext{
		UserID:       claims.UserID,
		TenantID:     claims.TenantID,
		RoleID:       claims.RoleID,
		Action:       req.Action,
		ResourceType: req.Resource,
		Timestamp:    time.Now(),
		IsEmergency:  req.IsEmergency,
		Attributes:   make(map[string]interface{}),
	}

	if req.ResourceID != nil {
		policyCtx.ResourceID = *req.ResourceID
	}

	err = pe.Evaluate(policyCtx, policies)
	if err != nil {
		return err
	}

	return nil
}

// BreakGlassAccess gère l'accès d'urgence (break-glass)
func (pe *PolicyEngine) BreakGlassAccess(ctx context.Context, userID, tenantID, resourceID, reason string) error {
	// Créer un log d'audit CRITIQUE pour l'accès d'urgence
	auditLog := &models.AuditLog{
		UserID:          userID,
		TenantID:        tenantID,
		Action:          models.AuditActionEmergencyAccess,
		Resource:        "break_glass",
		ResourceID:      &resourceID,
		Level:           models.AuditLevelCritical,
		Status:          "SUCCESS",
		Description:     "Emergency break-glass access activated",
		IsEmergency:     true,
		EmergencyReason: &reason,
	}

	return pe.db.Create(auditLog).Error
}
