package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/config"
	"github.com/synchrodev/backend/internal/github"
)

type Server struct {
	cfg *config.Config
	db  *sql.DB
	jwt *auth.JWTService
	gh  github.Client
}

func NewServer(cfg *config.Config, db *sql.DB, jwt *auth.JWTService, gh github.Client) *Server {
	return &Server{cfg: cfg, db: db, jwt: jwt, gh: gh}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/healthz"}}))

	r.Use(cors.New(cors.Config{
		AllowOrigins:     s.cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC(), "github_mode": s.cfg.GitHubMode})
	})

	// --- Public ---
	r.POST("/api/auth/key-exchange", s.handleKeyExchange)

	// --- Protected (any authenticated user) ---
	api := r.Group("/api")
	api.Use(auth.Required(s.jwt))
	api.GET("/me", s.handleMe)

	// --- Developer endpoints ---
	dev := api.Group("/dev")
	dev.GET("/dashboard", s.handleDevDashboard)
	dev.GET("/workspace", s.handleDevWorkspace)
	dev.GET("/tasks", s.handleDevTasks)
	dev.PATCH("/tasks/:id/status", s.handleDevTaskStatus)
	dev.GET("/time-entries", s.handleListMyTimeEntries)
	dev.POST("/time-entries/start", s.handleStartTimer)
	dev.POST("/time-entries/:id/stop", s.handleStopTimer)

	// --- Admin endpoints (role-gated) ---
	admin := api.Group("/admin")
	admin.Use(auth.AdminOnly())

	admin.GET("/developers", s.handleListDevelopers)
	admin.POST("/developers", s.handleCreateDeveloper)
	admin.DELETE("/developers/:id", s.handleDeactivateDeveloper)
	admin.POST("/developers/:id/keys", s.handleCreateAccessKey)

	admin.GET("/keys", s.handleListAccessKeys)
	admin.DELETE("/keys/:id", s.handleRevokeAccessKey)

	admin.GET("/projects", s.handleListProjects)
	admin.POST("/projects", s.handleCreateProject)
	admin.GET("/projects/:id", s.handleGetProject)
	admin.PATCH("/projects/:id", s.handleUpdateProject)
	admin.DELETE("/projects/:id", s.handleDeleteProject)

	admin.GET("/tasks", s.handleListTasks)
	admin.POST("/tasks", s.handleCreateTask)
	admin.PATCH("/tasks/:id", s.handleUpdateTask)
	admin.DELETE("/tasks/:id", s.handleDeleteTask)

	admin.GET("/monitoring/workspaces", s.handleMonitoringWorkspaces)
	admin.GET("/analytics/gantt", s.handleGanttData)
	admin.GET("/analytics/performance", s.handlePerformanceAnalytics)

	return r
}
