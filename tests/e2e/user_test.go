package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Auto migrate
	db.AutoMigrate(&User{})

	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB()
	repo := NewUserRepository(db)

	user := &User{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	err := repo.Create(user)
	assert.NoError(t, err)
	assert.NotZero(t, user.ID)
}

func TestUserRepository_FindByEmail(t *testing.T) {
	db := setupTestDB()
	repo := NewUserRepository(db)

	// Créer un utilisateur
	user := &User{
		Email:     "find@example.com",
		Password:  "password123",
		FirstName: "Find",
		LastName:  "Me",
	}
	repo.Create(user)

	// Trouver par email
	found, err := repo.FindByEmail("find@example.com")
	assert.NoError(t, err)
	assert.Equal(t, user.Email, found.Email)
}

func TestUserRepository_EmailExists(t *testing.T) {
	db := setupTestDB()
	repo := NewUserRepository(db)

	user := &User{
		Email:     "exists@example.com",
		Password:  "password123",
		FirstName: "Exists",
		LastName:  "Test",
	}
	repo.Create(user)

	// Test email existant
	exists, err := repo.EmailExists("exists@example.com")
	assert.NoError(t, err)
	assert.True(t, exists)

	// Test email non existant
	notExists, err := repo.EmailExists("notfound@example.com")
	assert.NoError(t, err)
	assert.False(t, notExists)
}

func TestUser_CheckPassword(t *testing.T) {
	user := &User{
		Email:     "password@example.com",
		Password:  "mypassword",
		FirstName: "Password",
		LastName:  "Test",
	}

	// Simuler le hook BeforeCreate
	user.SetPassword("mypassword")

	// Test mot de passe correct
	assert.True(t, user.CheckPassword("mypassword"))

	// Test mot de passe incorrect
	assert.False(t, user.CheckPassword("wrongpassword"))
}