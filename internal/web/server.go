package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	"satlogagent/internal/auth"
	"satlogagent/internal/config"
	"satlogagent/internal/logger"
	"satlogagent/internal/transfer"
)

//go:embed static
var staticFiles embed.FS

type Server struct {
	config          *config.Config
	authManager     *auth.AuthManager
	transferManager transfer.ITransferManager
	router          *gin.Engine
	port            int
}

func NewServer(cfg *config.Config, am *auth.AuthManager, tm transfer.ITransferManager) *Server {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())

	server := &Server{
		config:          cfg,
		authManager:     am,
		transferManager: tm,
		router:          router,
		port:            cfg.App.WebServerPort,
	}

	server.setupRoutes()

	return server
}

func (s *Server) setupRoutes() {
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		logger.Error("Failed to load static files: %v", err)
		staticFS = nil
	}

	if staticFS != nil {
		s.router.StaticFS("/static", http.FS(staticFS))
		s.router.GET("/", func(c *gin.Context) {
			data, err := staticFiles.ReadFile("static/index.html")
			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to load page")
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", data)
		})
	}

	api := s.router.Group("/api")
	{
		api.POST("/login", s.handleLogin)
		api.POST("/logout", s.authMiddleware(), s.handleLogout)

		api.GET("/status", s.authMiddleware(), s.handleGetStatus)
		api.GET("/config", s.authMiddleware(), s.handleGetConfig)
		api.POST("/config", s.authMiddleware(), s.handleSaveConfig)

		api.GET("/transfers", s.authMiddleware(), s.handleGetTransfers)
	}
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.Query("token")
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization token"})
			c.Abort()
			return
		}

		session, err := s.authManager.ValidateSession(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired session"})
			c.Abort()
			return
		}

		c.Set("username", session.Username)
		c.Next()
	}
}

func (s *Server) handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	token, err := s.authManager.Authenticate(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	logger.Info("User %s logged in", req.Username)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (s *Server) handleLogout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		token = c.Query("token")
	}

	s.authManager.Logout(token)

	username := c.GetString("username")
	logger.Info("User %s logged out", username)

	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}

func (s *Server) handleGetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "running",
		"servers": len(s.config.App.Servers),
	})
}

func (s *Server) handleGetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, s.config)
}

func (s *Server) handleSaveConfig(c *gin.Context) {
	var newConfig config.Config

	if err := c.ShouldBindJSON(&newConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid config format"})
		return
	}

	if err := config.Save(&newConfig); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save config"})
		return
	}

	s.config = &newConfig

	username := c.GetString("username")
	logger.Info("Configuration updated by user %s", username)

	c.JSON(http.StatusOK, gin.H{"message": "config saved successfully"})
}

func (s *Server) handleGetTransfers(c *gin.Context) {
	statuses := s.transferManager.GetAllStatuses()
	c.JSON(http.StatusOK, statuses)
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("127.0.0.1:%d", s.port)
	logger.Info("Starting web server on %s", addr)

	go func() {
		if err := s.router.Run(addr); err != nil {
			logger.Error("Web server error: %v", err)
		}
	}()

	return nil
}
