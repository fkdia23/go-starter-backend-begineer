package controllers

import (
	"net/http"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/internal/views"
	"start_golang_backend_beginner/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserController gère les requêtes liées aux utilisateurs
type UserController struct {
	userRepo *models.UserRepository
}

// NewUserController crée une nouvelle instance du contrôleur
func NewUserController(userRepo *models.UserRepository) *UserController {
	return &UserController{userRepo: userRepo}
}

// Register godoc
// @Summary Créer un nouvel utilisateur
// @Description Enregistre un nouvel utilisateur dans la base de données
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.CreateUserDTO true "Données utilisateur"
// @Success 201 {object} views.Response
// @Failure 400 {object} views.Response
// @Failure 500 {object} views.Response
// @Router /users/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var dto models.CreateUserDTO

	// Validation des données
	if err := c.ShouldBindJSON(&dto); err != nil {
		views.ValidationErrorResponse(c, err.Error())
		return
	}

	// Vérifier si l'email existe déjà
	exists, err := uc.userRepo.EmailExists(dto.Email)
	if err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la vérification de l'email", err)
		return
	}
	if exists {
		views.ErrorResponse(c, http.StatusBadRequest, "Cet email est déjà utilisé", nil)
		return
	}

	// Créer l'utilisateur
	user := &models.User{
		Email:     dto.Email,
		Password:  dto.Password, // Sera hashé par le hook BeforeCreate
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		IsActive:  true,
	}

	if err := uc.userRepo.Create(user); err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la création de l'utilisateur", err)
		return
	}

	// Retourner la réponse sans le mot de passe
	userResponse := models.ToUserResponseDTO(user)
	views.SuccessResponse(c, http.StatusCreated, "Utilisateur créé avec succès", userResponse)
}

// Login godoc
// @Summary Connexion utilisateur
// @Description Authentifie un utilisateur et retourne un token JWT
// @Tags users
// @Accept json
// @Produce json
// @Param credentials body models.LoginDTO true "Identifiants"
// @Success 200 {object} views.Response
// @Failure 400 {object} views.Response
// @Failure 401 {object} views.Response
// @Router /users/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var dto models.LoginDTO

	if err := c.ShouldBindJSON(&dto); err != nil {
		views.ValidationErrorResponse(c, err.Error())
		return
	}

	// Trouver l'utilisateur par email
	user, err := uc.userRepo.FindByEmail(dto.Email)
	if err != nil {
		views.ErrorResponse(c, http.StatusUnauthorized, "Email ou mot de passe incorrect", nil)
		return
	}

	// Vérifier le mot de passe
	if !user.CheckPassword(dto.Password) {
		views.ErrorResponse(c, http.StatusUnauthorized, "Email ou mot de passe incorrect", nil)
		return
	}

	// Générer le token JWT
	token, err := utils.GenerateJWT(user.ID, user.Email)
	if err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la génération du token", err)
		return
	}

	views.SuccessResponse(c, http.StatusOK, "Connexion réussie", gin.H{
		"token": token,
		"user":  models.ToUserResponseDTO(user),
	})
}

// GetUser godoc
// @Summary Récupérer un utilisateur
// @Description Récupère les informations d'un utilisateur par son ID
// @Tags users
// @Produce json
// @Param id path int true "ID utilisateur"
// @Success 200 {object} views.Response
// @Failure 404 {object} views.Response
// @Security BearerAuth
// @Router /users/{id} [get]
func (uc *UserController) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		views.ErrorResponse(c, http.StatusBadRequest, "ID invalide", err)
		return
	}

	user, err := uc.userRepo.FindByID(uint(id))
	if err != nil {
		views.ErrorResponse(c, http.StatusNotFound, "Utilisateur non trouvé", err)
		return
	}

	userResponse := models.ToUserResponseDTO(user)
	views.SuccessResponse(c, http.StatusOK, "Utilisateur récupéré", userResponse)
}

// GetAllUsers godoc
// @Summary Liste des utilisateurs
// @Description Récupère la liste de tous les utilisateurs
// @Tags users
// @Produce json
// @Param limit query int false "Nombre d'éléments" default(10)
// @Param offset query int false "Décalage" default(0)
// @Success 200 {object} views.Response
// @Security BearerAuth
// @Router /users [get]
func (uc *UserController) GetAllUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, err := uc.userRepo.FindAll(limit, offset)
	if err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la récupération des utilisateurs", err)
		return
	}

	// Convertir en DTOs
	var userResponses []models.UserResponseDTO
	for _, user := range users {
		userResponses = append(userResponses, models.ToUserResponseDTO(&user))
	}

	views.SuccessResponse(c, http.StatusOK, "Liste des utilisateurs", userResponses)
}

// UpdateUser godoc
// @Summary Mettre à jour un utilisateur
// @Description Met à jour les informations d'un utilisateur
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "ID utilisateur"
// @Param user body models.UpdateUserDTO true "Données à mettre à jour"
// @Success 200 {object} views.Response
// @Failure 400 {object} views.Response
// @Failure 404 {object} views.Response
// @Security BearerAuth
// @Router /users/{id} [put]
func (uc *UserController) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		views.ErrorResponse(c, http.StatusBadRequest, "ID invalide", err)
		return
	}

	var dto models.UpdateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		views.ValidationErrorResponse(c, err.Error())
		return
	}

	user, err := uc.userRepo.FindByID(uint(id))
	if err != nil {
		views.ErrorResponse(c, http.StatusNotFound, "Utilisateur non trouvé", err)
		return
	}

	// Mettre à jour les champs
	if dto.FirstName != "" {
		user.FirstName = dto.FirstName
	}
	if dto.LastName != "" {
		user.LastName = dto.LastName
	}
	if dto.Email != "" {
		user.Email = dto.Email
	}

	if err := uc.userRepo.Update(user); err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la mise à jour", err)
		return
	}

	userResponse := models.ToUserResponseDTO(user)
	views.SuccessResponse(c, http.StatusOK, "Utilisateur mis à jour", userResponse)
}

// DeleteUser godoc
// @Summary Supprimer un utilisateur
// @Description Supprime un utilisateur (soft delete)
// @Tags users
// @Produce json
// @Param id path int true "ID utilisateur"
// @Success 200 {object} views.Response
// @Failure 400 {object} views.Response
// @Security BearerAuth
// @Router /users/{id} [delete]
func (uc *UserController) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		views.ErrorResponse(c, http.StatusBadRequest, "ID invalide", err)
		return
	}

	if err := uc.userRepo.Delete(uint(id)); err != nil {
		views.ErrorResponse(c, http.StatusInternalServerError, "Erreur lors de la suppression", err)
		return
	}

	views.SuccessResponse(c, http.StatusOK, "Utilisateur supprimé", nil)
}