package routes

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"server/internal/models"
	"server/internal/repositories"
	"server/internal/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	_ "github.com/joho/godotenv/autoload"
)

var passwordValidator validator.Func = func(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	// Length check
	if len(password) < 8 || len(password) > 15 {
		return false
	}

	// At least one lowercase
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)

	// At least one uppercase
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)

	// At least one digit
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)

	// At least one special character
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)
	match := hasLower && hasUpper && hasDigit && hasSpecial
	fmt.Println("Match %v", match)

	return hasLower && hasUpper && hasDigit && hasSpecial
}

/* var passwordValidator validator.Func = func(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	// Example: At least 8 chars, 1 uppercase, 1 lowercase, 1 digit, 1 special
	// character
	regex := `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^a-zA-Z\d]).{8,15}$`
	match, _ := regexp.MatchString(regex, password)
	fmt.Println("DEBUG Password:", password)
	return match
} */

type signInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password"`
}

func (r *Routes) LoginHandler(c *gin.Context) {
	var request signInRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		slog.Error("validation error", "event", "validating_user_request")
		return
	}

	userRespository := repositories.NewUserRepository(r.db)
	user, err := userRespository.GetUserByEmail(c.Request.Context(), request.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Are you sure you have an account here"})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	if string(hashedPassword) != user.Password {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email or password"})
		return
	}

	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")

	accessToken, err := utils.GenerateJWT(user.FirstName, []byte(accessTokenSecret), time.Now().Add(time.Minute*15).Unix())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error("Access token generation error", "event", "access_token_creation", "user", user.ID)
		return
	}

	refreshToken, refreshTokenHashed, err := utils.GenerateAndHashRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error("Refresh token generation error", "event", "refresh_token_creation", "user", user.ID)
		return
	}

	refreshTokenExpiry := time.Now().Add(time.Hour * 24 * 7)

	refresh := models.RefreshToken{
		Token:     refreshTokenHashed,
		ExpiresAt: refreshTokenExpiry,
		Revoked:   false,
	}

	refreshTokenRepo := repositories.NewRefreshTokenRepository(r.db)
	_, err = refreshTokenRepo.CreateRefreshToken(c.Request.Context(), refresh)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error("Db error", "event", "refresh_token_save_db", "user_id", user.ID)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sign in successfull", "data": gin.H{"refresh_token": refreshToken, "access_token": accessToken, "user_id": user.ID}})

}

type signUpRequest struct {
	FirstName string `json:"firstname" binding:"required,gte=5,lte=50"`
	LastName  string `json:"lastname" binding:"required,gte=5,lte=50"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,password"`
}

func (r *Routes) SignUpHandler(c *gin.Context) {
	var request signUpRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		slog.Error("validation error", "event", "validating_user_request", "user", request.FirstName)
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	user := models.User{
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Password:  string(hashedPassword),
	}

	userRepository := repositories.NewUserRepository(r.db)
	userRes, err := userRepository.CreateUser(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occured on our server"})
		slog.Error(err.Error(), "event", "user creation", "user_id", userRes.ID)
		return
	}

	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")

	accessToken, err := utils.GenerateJWT(user.FirstName, []byte(accessTokenSecret), time.Now().Add(time.Minute*15).Unix())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error("Access token generation error", "event", "access_token_creation", "user_id", userRes.ID)
		return
	}

	refreshToken, refreshTokenHashed, err := utils.GenerateAndHashRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error("Refresh token generation error", "event", "refresh_token_creation", "user_id", userRes.ID)
		return
	}

	refreshTokenExpiry := time.Now().Add(time.Hour * 24 * 7)

	refresh := models.RefreshToken{
		UserID:    userRes.ID,
		Token:     refreshTokenHashed,
		ExpiresAt: refreshTokenExpiry,
		Revoked:   false,
	}

	refreshTokenRepo := repositories.NewRefreshTokenRepository(r.db)
	_, err = refreshTokenRepo.CreateRefreshToken(c.Request.Context(), refresh)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		slog.Error(err.Error(), "event", "refresh_token_save_db", "user_id", user.ID)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sign up successful", "data": gin.H{"refresh_token": refreshToken, "access_token": accessToken, "user_id": userRes.ID}})
}

type accessTokenRequest struct {
	AccessToken string `json:"access_token" binding:"required"`
}

func (r *Routes) ValidateAccessTokenHandler(c *gin.Context) {
	var request accessTokenRequest

	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Access token required"})
		return
	}

	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")
	_, err := utils.ValidateJWT(request.AccessToken, []byte(accessTokenSecret))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Access token expired"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Valid access token"})
}

type validateRefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (r *Routes) ValidateRefreshTokenHandler(c *gin.Context) {
	var request validateRefreshTokenRequest
	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Refresh token required"})
		return
	}

	refresTokenRepo := repositories.NewRefreshTokenRepository(r.db)
	refreshTokenRes, err := refresTokenRepo.GetRefreshToken(c.Request.Context(), request.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	if refreshTokenRes.ExpiresAt == time.Now() || refreshTokenRes.Revoked {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
	}

	c.JSON(http.StatusOK, gin.H{"message": "Valid refresh token"})
}

type refreshTokenRefreshRequest struct {
	Firstname string `json:"firstname" binding:"required"`
}

func (r *Routes) RefreshTokenHandler(c *gin.Context) {
	var request refreshTokenRefreshRequest
	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "firstname required"})
	}

	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")

	accessToken, err := utils.GenerateJWT(request.Firstname, []byte(accessTokenSecret), time.Now().Add(time.Minute*15).Unix())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		return
	}

	refreshToken, refreshTokenHashed, err := utils.GenerateAndHashRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		return
	}

	refreshTokenExpiry := time.Now().Add(time.Hour * 24 * 7)

	refresh := models.RefreshToken{
		Token:     refreshTokenHashed,
		ExpiresAt: refreshTokenExpiry,
		Revoked:   false,
	}

	refreshTokenRepo := repositories.NewRefreshTokenRepository(r.db)
	_, err = refreshTokenRepo.CreateRefreshToken(c.Request.Context(), refresh)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occcured on our server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Token refresh successful", "data": gin.H{"refresh_token": refreshToken, "access_token": accessToken}})
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (r *Routes) LogoutHandler(c *gin.Context) {
	var request logoutRequest
	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh token required"})
	}

	refresTokenRepo := repositories.NewRefreshTokenRepository(r.db)
	refreshTokenRes, err := refresTokenRepo.GetRefreshToken(c.Request.Context(), request.RefreshToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid refresh token"})
		return
	}

	if refreshTokenRes.ExpiresAt == time.Now() || refreshTokenRes.Revoked {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid refresh token"})
	}

	rowsCount, err := refresTokenRepo.UpdateRefreshToken(c.Request.Context(), request.RefreshToken, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occured on our server"})
		return
	}

	if rowsCount == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occured on our server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messsage": "Log out successful"})

}
