package routes

import (
	"net/http"
	"reflect"
	"server/internal/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/go-playground/validator/v10"
)

type Routes struct {
	db *database.Service
}

func NewRoutes(db *database.Service) *Routes {
	return &Routes{db: db}
}

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) ValidateStruct(obj interface{}) error {
	if kind := reflect.TypeOf(obj).Kind(); kind == reflect.Struct {
		return cv.validator.Struct(obj)
	}
	return nil
}

func (cv *CustomValidator) Engine() interface{} {
	return cv.validator
}

func (r *Routes) RegisterRoutes() http.Handler {
	route := gin.Default()

	route.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://192.168.185.239:8080"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	// Register custom validator
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("password", passwordValidator)
	}

	api := route.Group("/api")

	api.GET("/", r.HelloWorldHandler)
	api.POST("/auth/login", r.LoginHandler)
	api.POST("/auth/signup", r.SignUpHandler)
	api.POST("/auth/validateAccessToken", r.ValidateAccessTokenHandler)
	api.POST("/auth/validateRefreshToken", r.ValidateRefreshTokenHandler)
	/* api.POST("/auth/refreshTokens", r.RefreshTokenHandler) */

	api.GET("/health", r.healthHandler)

	return route
}

func (r *Routes) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func (r *Routes) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, r.db.Health())
}
