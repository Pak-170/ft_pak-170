package server

import (
	"go_pakito/models"
	"log"
	"net/http"
	"os"

	"gorm.io/gorm"

	"context"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate


func NewRouter(ctx context.Context, db *gorm.DB) *gin.Engine{
	// NEW: Without a valid TOTP_ENC_KEY, the server will not start
	if err := CheckTOTPConfig(); err != nil {
		log.Fatal(err)
	}

	var hub Hub = newHub(db)

	go hub.run(ctx)
	validate = validator.New(validator.WithRequiredStructEnabled())

	r := gin.Default()
	if err := r.SetTrustedProxies([]string{"172.16.0.0/12"}); err != nil {
		log.Fatal(err)
	}
	r.StaticFile("/favicon.ico", "../frontend/public/favicon.png")

	// --- autentication (publics) ---
	r.POST("/api/register", hub.Register(db))
	r.POST("/api/login", Login(db))
	r.POST("/api/login/2fa", LoginTOTP(db)) // NEW: Second step of the login process
	r.POST("/api/logout", Logout(db))

	protected := r.Group("/api", Auth(db))
	{
		protected.GET("/me", func(c *gin.Context) {
			var u models.User
			userID := UserID(c)
			if err := db.First(&u, userID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
				return
			}
			// if hub.clients[userID] != nil {
			// 	hub.clients[userID].online = true
			// }
			c.JSON(http.StatusOK, u)
		})
		protected.POST("/chats", hub.postChats)
		protected.GET("/chats", hub.getChats)
		protected.GET("/users", hub.getUsers)
		protected.GET("/chat", hub.handleWS)

		// 2FA (the group already includes the /api prefix)
		protected.POST("/me/2fa/setup", TOTPSetup(db))
		protected.POST("/me/2fa/enable", TOTPEnable(db))
		protected.POST("/me/2fa/disable", TOTPDisable(db))
	}
	return r
}

func InitServer(ctx context.Context, db *gorm.DB) {
	r := NewRouter(ctx, db)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // para ejecutar fuera de Docker
	}
	r.Run(":" + port)
}