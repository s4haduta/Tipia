package server

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/example/saweriax/internal/config"
	"github.com/example/saweriax/internal/db"
	"github.com/example/saweriax/internal/handlers"
	"github.com/example/saweriax/internal/models"
	"github.com/example/saweriax/internal/sse"
)

func corsMiddleware(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowAll := false
		for _, o := range allowedOrigins {
			if o == "*" {
				allowAll = true
				break
			}
		}
		if allowAll {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" {
			for _, o := range allowedOrigins {
				if strings.EqualFold(o, origin) {
					c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
					break
				}
			}
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,Accept,Origin,X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func Run() error {
	cfg := config.Load()

	gormDB, err := db.Connect(cfg.DatabaseURL, cfg.Env == "development")
	if err != nil {
		return err
	}
	if err := gormDB.AutoMigrate(&models.User{}, &models.Creator{}, &models.Donation{}); err != nil {
		return err
	}

	hub := sse.NewHub()
	h := handlers.New(gormDB, hub, cfg.MediaDir)

	r := gin.Default()
	r.Use(corsMiddleware(cfg.CORSOrigins))

	// Static media files
	r.StaticFS("/media", http.Dir(cfg.MediaDir))

	// Public routes
	r.GET("/health", h.Health)
	r.GET("/creator/:slug", h.GetCreator)
	r.POST("/creator/:slug/donations", h.CreateDonation)

	// Overlay stream for OBS etc.
	r.GET("/overlay/:slug/stream", h.SubscribeOverlay)

	// Media upload
	r.POST("/media/upload", h.UploadMedia)

	addr := ":" + cfg.Port
	log.Printf("server listening on %s", addr)
	return r.Run(addr)
}
