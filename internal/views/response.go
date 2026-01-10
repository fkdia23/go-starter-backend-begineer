package views

import "github.com/gin-gonic/gin"

// Response représente une réponse API standard
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SuccessResponse retourne une réponse de succès
func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ErrorResponse retourne une réponse d'erreur
func ErrorResponse(c *gin.Context, statusCode int, message string, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}

	c.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   errorMsg,
	})
}

// ValidationErrorResponse retourne une réponse d'erreur de validation
func ValidationErrorResponse(c *gin.Context, errors interface{}) {
	c.JSON(400, Response{
		Success: false,
		Message: "Erreur de validation",
		Data:    errors,
	})
}