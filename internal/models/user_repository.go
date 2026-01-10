package models

import (
	"errors"

	"gorm.io/gorm"
)

// UserRepository gère l'accès aux données des utilisateurs
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository crée une nouvelle instance du repository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create crée un nouvel utilisateur
func (r *UserRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

// FindByID trouve un utilisateur par son ID
func (r *UserRepository) FindByID(id uint) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("utilisateur non trouvé")
		}
		return nil, err
	}
	return &user, nil
}

// FindByEmail trouve un utilisateur par son email
func (r *UserRepository) FindByEmail(email string) (*User, error) {
	var user User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("utilisateur non trouvé")
		}
		return nil, err
	}
	return &user, nil
}

// FindAll récupère tous les utilisateurs
func (r *UserRepository) FindAll(limit, offset int) ([]User, error) {
	var users []User
	err := r.db.Limit(limit).Offset(offset).Find(&users).Error
	return users, err
}

// Update met à jour un utilisateur
func (r *UserRepository) Update(user *User) error {
	return r.db.Save(user).Error
}

// Delete supprime un utilisateur (soft delete)
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&User{}, id).Error
}

// EmailExists vérifie si un email existe déjà
func (r *UserRepository) EmailExists(email string) (bool, error) {
	var count int64
	err := r.db.Model(&User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}