package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"start_golang_backend_beginner/internal/config"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/pkg/utils"
)

var DB *gorm.DB

// ConnectDB établit la connexion à la base de données Supabase
func ConnectDB() {
	var err error

	// Configuration GORM avec log level approprié
	logLevel := logger.Info
	if config.AppConfig.Env == "production" {
		logLevel = logger.Warn
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// Connexion à PostgreSQL (Supabase)
	DB, err = gorm.Open(postgres.Open(config.AppConfig.SupabaseDBURL), gormConfig)
	if err != nil {
		log.Fatal("❌ Échec de connexion à la base de données:", err)
	}

	// Configuration du pool de connexions
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("❌ Erreur lors de la récupération de l'instance DB:", err)
	}

	// Pool de connexions optimisé
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test de connexion
	if err := sqlDB.Ping(); err != nil {
		log.Fatal("❌ Impossible de ping la base de données:", err)
	}

	fmt.Println("✅ Connexion à Supabase établie avec succès!")
}

// AutoMigrate exécute les migrations automatiques pour les modèles du système RBAC
func AutoMigrate(params_models ...interface{}) {
	if len(params_models) > 0 {
		// Migrations personnalisées
		err := DB.AutoMigrate(params_models...)
		if err != nil {
			log.Fatal("❌ Erreur lors de la migration:", err)
		}
	} else {
		// Migrations par défaut du système RBAC
		fmt.Println("🔄 Exécution des migrations RBAC multi-tenant...")

		err := DB.AutoMigrate(
			// Tables de base
			&models.Tenant{},
			&models.User{},
			&models.Role{},
			&models.Permission{},

			// Tables pivot
			&models.RolePermission{},

			// Structures organisationnelles
			&models.Pole{},
			&models.Service{},

			// Association multi-tenant (PIVOT CENTRALE)
			&models.UserTenantRole{},

			// Audit
			&models.AuditLog{},
		)

		if err != nil {
			log.Fatal("❌ Erreur lors de la migration:", err)
		}
	}

	fmt.Println("✅ Migrations effectuées avec succès!")
}

// SeedTestData insère des données de test pour le développement avec scénarios multi-tenant
func SeedTestData() error {
	// Vérifier si des données existent déjà
	var count int64
	if err := DB.Model(&models.Role{}).Count(&count).Error; err != nil {
		return fmt.Errorf("erreur lors de la vérification des données existantes: %w", err)
	}

	if count > 0 {
		fmt.Println("⏭️  Données déjà présentes, skip seed")
		return nil
	}

	fmt.Println("🌱 Création des données de test avec scénarios multi-tenant...")

	// ===== CRÉER LES RÔLES =====
	roles := []models.Role{
		{Name: "Patient", Code: "PATIENT", Description: "Patient de l'établissement", Level: models.RoleLevelPatient, IsSystem: true, RequireMFA: false},
		{Name: "Interne", Code: "INTERNE", Description: "Médecin en formation", Level: models.RoleLevelInterne, IsSystem: true, RequireMFA: true},
		{Name: "Infirmier", Code: "INFIRMIER", Description: "Infirmier diplômé d'État", Level: models.RoleLevelInfirmier, IsSystem: true, RequireMFA: true},
		{Name: "Médecin", Code: "MEDECIN", Description: "Médecin praticien", Level: models.RoleLevelMedecin, IsSystem: true, RequireMFA: true},
		{Name: "Chef de Service", Code: "CHEF_SERVICE", Description: "Responsable d'un service médical", Level: models.RoleLevelChefService, IsSystem: true, RequireMFA: true},
		{Name: "Directeur Général", Code: "DIRECTEUR", Description: "Directeur de l'établissement", Level: models.RoleLevelDirecteur, IsSystem: true, RequireMFA: true},
		{Name: "Super Directeur", Code: "SUPER_DIRECTEUR", Description: "Directeur multi-établissements", Level: models.RoleLevelSuperDirecteur, IsSystem: true, RequireMFA: true},
		{Name: "Administrateur Système", Code: "ADMIN", Description: "Administrateur technique de la plateforme", Level: models.RoleLevelAdmin, IsSystem: true, RequireMFA: true},
	}

	for _, role := range roles {
		if err := DB.Create(&role).Error; err != nil {
			return fmt.Errorf("échec création du rôle %s: %w", role.Code, err)
		}
	}
	fmt.Println("  ✅ 8 rôles créés")

	// Récupérer les rôles pour référence
	var (
		patientRole        models.Role
		infirmierRole      models.Role
		medecinRole        models.Role
		chefServiceRole    models.Role
		directeurRole      models.Role
		superDirecteurRole models.Role
		adminRole          models.Role
	)
	DB.Where("code = ?", "PATIENT").First(&patientRole)
	DB.Where("code = ?", "INFIRMIER").First(&infirmierRole)
	DB.Where("code = ?", "MEDECIN").First(&medecinRole)
	DB.Where("code = ?", "CHEF_SERVICE").First(&chefServiceRole)
	DB.Where("code = ?", "DIRECTEUR").First(&directeurRole)
	DB.Where("code = ?", "SUPER_DIRECTEUR").First(&superDirecteurRole)
	DB.Where("code = ?", "ADMIN").First(&adminRole)

	// ===== CRÉER DES PERMISSIONS DE BASE =====
	permissions := []models.Permission{
		// Patients
		{Name: "Lire ses propres données", Code: "read:patient:self", Resource: "patient", Action: "read", Scope: models.ScopeSelf, IsSystem: true},
		{Name: "Lire patients du service", Code: "read:patient:service", Resource: "patient", Action: "read", Scope: models.ScopeService, IsSystem: true},
		{Name: "Lire patients de l'hôpital", Code: "read:patient:hospital", Resource: "patient", Action: "read", Scope: models.ScopeHospital, IsSystem: true},
		{Name: "Modifier patients du service", Code: "write:patient:service", Resource: "patient", Action: "write", Scope: models.ScopeService, IsSystem: true},
		{Name: "Créer des patients", Code: "create:patient:service", Resource: "patient", Action: "create", Scope: models.ScopeService, IsSystem: true},

		// Dossiers
		{Name: "Lire son dossier", Code: "read:dossier:self", Resource: "dossier", Action: "read", Scope: models.ScopeSelf, IsSystem: true},
		{Name: "Lire dossiers du service", Code: "read:dossier:service", Resource: "dossier", Action: "read", Scope: models.ScopeService, IsSystem: true},
		{Name: "Modifier dossiers du service", Code: "write:dossier:service", Resource: "dossier", Action: "write", Scope: models.ScopeService, IsSystem: true},

		// Admin
		{Name: "Gérer utilisateurs", Code: "manage:users:hospital", Resource: "users", Action: "manage", Scope: models.ScopeHospital, IsSystem: true},
		{Name: "Gérer rôles", Code: "manage:roles:system", Resource: "roles", Action: "manage", Scope: models.ScopeSystem, IsSystem: true},
	}

	for _, perm := range permissions {
		if err := DB.Create(&perm).Error; err != nil {
			return fmt.Errorf("échec création de la permission %s: %w", perm.Code, err)
		}
	}
	fmt.Println("  ✅ 10 permissions créées")

	// ===== ASSIGNER PERMISSIONS AUX RÔLES =====
	var medecinPerms []models.Permission
	if err := DB.Where("code IN ?", []string{
		"read:patient:service", "write:patient:service", "create:patient:service",
		"read:dossier:service", "write:dossier:service",
	}).Find(&medecinPerms).Error; err != nil {
		return fmt.Errorf("échec récupération des permissions médecin: %w", err)
	}
	DB.Model(&medecinRole).Association("Permissions").Append(&medecinPerms)

	var infirmierPerms []models.Permission
	DB.Where("code IN ?", []string{
		"read:patient:service", "read:dossier:service", "write:dossier:service",
	}).Find(&infirmierPerms)
	DB.Model(&infirmierRole).Association("Permissions").Append(&infirmierPerms)

	var patientPerms []models.Permission
	DB.Where("code IN ?", []string{"read:patient:self", "read:dossier:self"}).Find(&patientPerms)
	DB.Model(&patientRole).Association("Permissions").Append(&patientPerms)

	var allPerms []models.Permission
	DB.Find(&allPerms)
	DB.Model(&adminRole).Association("Permissions").Append(&allPerms)

	fmt.Println("  ✅ Permissions assignées aux rôles")

	// ===== CRÉER DES TENANTS =====
	tenants := []models.Tenant{
		{
			Name:        "Hôpital Universitaire de Paris",
			Code:        "HUP",
			Type:        models.TenantTypeHospital,
			Status:      models.TenantStatusActive,
			City:        "Paris",
			Country:     "France",
			MFARequired: true,
		},
		{
			Name:        "Clinique Saint-Louis",
			Code:        "CSL",
			Type:        models.TenantTypeClinic,
			Status:      models.TenantStatusActive,
			City:        "Lyon",
			Country:     "France",
			MFARequired: true,
		},
		{
			Name:        "Centre Hospitalier de Marseille",
			Code:        "CHM",
			Type:        models.TenantTypeHospital,
			Status:      models.TenantStatusActive,
			City:        "Marseille",
			Country:     "France",
			MFARequired: true,
		},
	}

	for _, tenant := range tenants {
		if err := DB.Create(&tenant).Error; err != nil {
			return fmt.Errorf("échec création du tenant %s: %w", tenant.Code, err)
		}
	}
	fmt.Println("  ✅ 3 tenants créés")

	var hup, csl, chm models.Tenant
	DB.Where("code = ?", "HUP").First(&hup)
	DB.Where("code = ?", "CSL").First(&csl)
	DB.Where("code = ?", "CHM").First(&chm)

	// ===== CRÉER DES SERVICES =====
	services := []models.Service{
		// HUP
		{TenantID: hup.ID, Name: "Cardiologie", Code: "CARDIO_HUP", Description: "Service de cardiologie", IsActive: true},
		{TenantID: hup.ID, Name: "Urgences", Code: "URGENCES_HUP", Description: "Service des urgences", IsActive: true},
		{TenantID: hup.ID, Name: "Pédiatrie", Code: "PEDIATRIE_HUP", Description: "Service de pédiatrie", IsActive: true},

		// CSL
		{TenantID: csl.ID, Name: "Chirurgie", Code: "CHIRURGIE_CSL", Description: "Service de chirurgie", IsActive: true},
		{TenantID: csl.ID, Name: "Cardiologie", Code: "CARDIO_CSL", Description: "Service de cardiologie", IsActive: true},

		// CHM
		{TenantID: chm.ID, Name: "Neurologie", Code: "NEURO_CHM", Description: "Service de neurologie", IsActive: true},
	}

	for _, service := range services {
		if err := DB.Create(&service).Error; err != nil {
			return fmt.Errorf("échec création du service %s: %w", service.Code, err)
		}
	}
	fmt.Println("  ✅ 6 services créés")

	var cardioHup, urgencesHup, pediatrieHup, chirurgieCsl, cardioCsl, neuroCHM models.Service
	DB.Where("code = ?", "CARDIO_HUP").First(&cardioHup)
	DB.Where("code = ?", "URGENCES_HUP").First(&urgencesHup)
	DB.Where("code = ?", "PEDIATRIE_HUP").First(&pediatrieHup)
	DB.Where("code = ?", "CHIRURGIE_CSL").First(&chirurgieCsl)
	DB.Where("code = ?", "CARDIO_CSL").First(&cardioCsl)
	DB.Where("code = ?", "NEURO_CHM").First(&neuroCHM)

	passwordExpiry := time.Now().AddDate(0, 0, 90)

	// ===== SCÉNARIO 1: ADMIN SYSTÈME =====
	adminPassword, _ := utils.HashPassword("Admin@2024!")
	adminUsername := "admin_system"
	admin := models.User{
		Email:             "admin@hospital-platform.fr",
		Username:          adminUsername,
		Password:          adminPassword,
		FirstName:         "Administrateur",
		LastName:          "Système",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&admin)

	// Admin a accès à tous les tenants
	DB.Create(&models.UserTenantRole{UserID: admin.ID, TenantID: hup.ID, RoleID: adminRole.ID, ScopeType: models.ScopeSystem, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 2: SUPER DIRECTEUR MULTI-TENANT =====
	superDirPassword, _ := utils.HashPassword("SuperDir@2024!")
	superDirUsername := "super_directeur"
	superDirecteur := models.User{
		Email:             "directeur.general@health-group.fr",
		Username:          superDirUsername,
		Password:          superDirPassword,
		FirstName:         "Pierre",
		LastName:          "Directeur",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&superDirecteur)

	// Accès à 2 hôpitaux (HUP et CHM)
	DB.Create(&models.UserTenantRole{UserID: superDirecteur.ID, TenantID: hup.ID, RoleID: superDirecteurRole.ID, ScopeType: models.ScopeHospital, IsActive: true, Status: "ACTIVE"})
	DB.Create(&models.UserTenantRole{UserID: superDirecteur.ID, TenantID: chm.ID, RoleID: superDirecteurRole.ID, ScopeType: models.ScopeHospital, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 3: MÉDECIN SINGLE TENANT (HUP uniquement) =====
	medecin1Password, _ := utils.HashPassword("Medecin@2024!")
	medecin1Username := "dr.dupont"
	medecin1 := models.User{
		Email:             "dr.dupont@hospital.fr",
		Username:          medecin1Username,
		Password:          medecin1Password,
		FirstName:         "Jean",
		LastName:          "Dupont",
		NationalID:        "RPPS123456",
		Specialty:         "Cardiologie",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&medecin1)

	// Scope : Service Cardiologie HUP uniquement
	DB.Create(&models.UserTenantRole{UserID: medecin1.ID, TenantID: hup.ID, RoleID: medecinRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 4: MÉDECIN MULTI-TENANT (HUP + CSL) =====
	medecin2Password, _ := utils.HashPassword("Medecin@2024!")
	medecin2Username := "dr.bernard"
	medecin2 := models.User{
		Email:             "dr.bernard@health-group.fr",
		Username:          medecin2Username,
		Password:          medecin2Password,
		FirstName:         "Sophie",
		LastName:          "Bernard",
		NationalID:        "RPPS789012",
		Specialty:         "Cardiologie",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&medecin2)

	// Travaille dans 2 hôpitaux différents
	DB.Create(&models.UserTenantRole{UserID: medecin2.ID, TenantID: hup.ID, RoleID: medecinRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})
	DB.Create(&models.UserTenantRole{UserID: medecin2.ID, TenantID: csl.ID, RoleID: medecinRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioCsl.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 5: CHEF DE SERVICE MULTI-SERVICES (HUP) =====
	chefPassword, _ := utils.HashPassword("Chef@2024!")
	chefUsername := "chef.martin"
	chefService := models.User{
		Email:             "chef.martin@hospital.fr",
		Username:          chefUsername,
		Password:          chefPassword,
		FirstName:         "Paul",
		LastName:          "Martin",
		NationalID:        "RPPS345678",
		Specialty:         "Médecine Générale",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&chefService)

	// Chef de 2 services dans le même hôpital
	DB.Create(&models.UserTenantRole{UserID: chefService.ID, TenantID: hup.ID, RoleID: chefServiceRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})
	DB.Create(&models.UserTenantRole{UserID: chefService.ID, TenantID: hup.ID, RoleID: chefServiceRole.ID, ScopeType: models.ScopeService, ScopeID: &urgencesHup.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 6: INFIRMIER SINGLE TENANT =====
	infirmier1Password, _ := utils.HashPassword("Infirmier@2024!")
	infirmier1Username := "marie.martin"
	infirmier1 := models.User{
		Email:             "marie.martin@hospital.fr",
		Username:          infirmier1Username,
		Password:          infirmier1Password,
		FirstName:         "Marie",
		LastName:          "Martin",
		NationalID:        "ADELI789012",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&infirmier1)

	DB.Create(&models.UserTenantRole{UserID: infirmier1.ID, TenantID: hup.ID, RoleID: infirmierRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 7: INFIRMIER MULTI-SERVICES (même hôpital) =====
	infirmier2Password, _ := utils.HashPassword("Infirmier@2024!")
	infirmier2Username := "julie.petit"
	infirmier2 := models.User{
		Email:             "julie.petit@hospital.fr",
		Username:          infirmier2Username,
		Password:          infirmier2Password,
		FirstName:         "Julie",
		LastName:          "Petit",
		NationalID:        "ADELI456789",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&infirmier2)

	// Travaille aux urgences et en pédiatrie
	DB.Create(&models.UserTenantRole{UserID: infirmier2.ID, TenantID: hup.ID, RoleID: infirmierRole.ID, ScopeType: models.ScopeService, ScopeID: &urgencesHup.ID, IsActive: true, Status: "ACTIVE"})
	DB.Create(&models.UserTenantRole{UserID: infirmier2.ID, TenantID: hup.ID, RoleID: infirmierRole.ID, ScopeType: models.ScopeService, ScopeID: &pediatrieHup.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 8: PATIENTS =====
	patient1Password, _ := utils.HashPassword("Patient@2024!")
	patient1Username := "jean.durand"
	patient1 := models.User{
		Email:             "jean.durand@email.fr",
		Username:          patient1Username,
		Password:          patient1Password,
		FirstName:         "Jean",
		LastName:          "Durand",
		NationalID:        "1234567890123",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&patient1)

	// Patient à HUP (Cardiologie)
	DB.Create(&models.UserTenantRole{UserID: patient1.ID, TenantID: hup.ID, RoleID: patientRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})

	patient2Password, _ := utils.HashPassword("Patient@2024!")
	patient2Username := "marie.blanc"
	patient2 := models.User{
		Email:             "marie.blanc@email.fr",
		Username:          patient2Username,
		Password:          patient2Password,
		FirstName:         "Marie",
		LastName:          "Blanc",
		NationalID:        "9876543210987",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&patient2)

	// Patient multi-tenant (suivi dans 2 hôpitaux)
	DB.Create(&models.UserTenantRole{UserID: patient2.ID, TenantID: hup.ID, RoleID: patientRole.ID, ScopeType: models.ScopeService, ScopeID: &cardioHup.ID, IsActive: true, Status: "ACTIVE"})
	DB.Create(&models.UserTenantRole{UserID: patient2.ID, TenantID: csl.ID, RoleID: patientRole.ID, ScopeType: models.ScopeService, ScopeID: &chirurgieCsl.ID, IsActive: true, Status: "ACTIVE"})

	// ===== SCÉNARIO 9: DIRECTEUR SINGLE TENANT =====
	directeurPassword, _ := utils.HashPassword("Directeur@2024!")
	directeurUsername := "directeur.lyon"
	directeur := models.User{
		Email:             "directeur@clinique-lyon.fr",
		Username:          directeurUsername,
		Password:          directeurPassword,
		FirstName:         "Marc",
		LastName:          "Directeur",
		Status:            models.UserStatusActive,
		EmailVerified:     true,
		MFAEnabled:        false,
		PasswordExpiresAt: &passwordExpiry,
	}
	DB.Create(&directeur)

	DB.Create(&models.UserTenantRole{UserID: directeur.ID, TenantID: csl.ID, RoleID: directeurRole.ID, ScopeType: models.ScopeHospital, IsActive: true, Status: "ACTIVE"})

	fmt.Println("  ✅ 11 utilisateurs créés avec scénarios variés")

	fmt.Println("\n📋 Résumé des scénarios de test:")
	fmt.Println("\n🏥 TENANTS:")
	fmt.Println("   • HUP - Hôpital Universitaire de Paris")
	fmt.Println("   • CSL - Clinique Saint-Louis (Lyon)")
	fmt.Println("   • CHM - Centre Hospitalier de Marseille")

	fmt.Println("\n🏢 SERVICES:")
	fmt.Println("   HUP: Cardiologie, Urgences, Pédiatrie")
	fmt.Println("   CSL: Chirurgie, Cardiologie")
	fmt.Println("   CHM: Neurologie")

	fmt.Println("\n👥 SCÉNARIOS UTILISATEURS:")
	fmt.Println("\n1️⃣  ADMIN SYSTÈME (tous tenants)")
	fmt.Println("   📧 admin@hospital-platform.fr / Admin@2024!")

	fmt.Println("\n2️⃣  SUPER DIRECTEUR (multi-tenant: HUP + CHM)")
	fmt.Println("   📧 directeur.general@health-group.fr / SuperDir@2024!")

	fmt.Println("\n3️⃣  MÉDECIN SINGLE TENANT (HUP - Cardiologie uniquement)")
	fmt.Println("   📧 dr.dupont@hospital.fr / Medecin@2024!")

	fmt.Println("\n4️⃣  MÉDECIN MULTI-TENANT (HUP Cardio + CSL Cardio)")
	fmt.Println("   📧 dr.bernard@health-group.fr / Medecin@2024!")

	fmt.Println("\n5️⃣  CHEF DE SERVICE (HUP - Cardiologie + Urgences)")
	fmt.Println("   📧 chef.martin@hospital.fr / Chef@2024!")

	fmt.Println("\n6️⃣  INFIRMIER SINGLE SERVICE (HUP - Cardiologie)")
	fmt.Println("   📧 marie.martin@hospital.fr / Infirmier@2024!")

	fmt.Println("\n7️⃣  INFIRMIER MULTI-SERVICES (HUP - Urgences + Pédiatrie)")
	fmt.Println("   📧 julie.petit@hospital.fr / Infirmier@2024!")

	fmt.Println("\n8️⃣  PATIENT SINGLE TENANT (HUP - Cardiologie)")
	fmt.Println("   📧 jean.durand@email.fr / Patient@2024!")

	fmt.Println("\n9️⃣  PATIENT MULTI-TENANT (HUP Cardio + CSL Chirurgie)")
	fmt.Println("   📧 marie.blanc@email.fr / Patient@2024!")

	fmt.Println("\n🔟 DIRECTEUR SINGLE TENANT (CSL uniquement)")
	fmt.Println("   📧 directeur@clinique-lyon.fr / Directeur@2024!")

	fmt.Println("\n🎯 CAS D'USAGE COUVERTS:")
	fmt.Println("   ✓ Single tenant, single service")
	fmt.Println("   ✓ Single tenant, multi-services")
	fmt.Println("   ✓ Multi-tenant, single service par tenant")
	fmt.Println("   ✓ Multi-tenant, multi-services")
	fmt.Println("   ✓ Rôles hiérarchiques (Patient → Admin)")
	fmt.Println("   ✓ Scopes variés (Self, Service, Hospital, System)")

	return nil
}

// GetDB retourne l'instance de la base de données
func GetDB() *gorm.DB {
	return DB
}
