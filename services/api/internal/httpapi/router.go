package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Dependencies struct {
	DB     *pgxpool.Pool
	Links  LinkStore
	Logger *slog.Logger
}

func NewRouter(deps Dependencies) *gin.Engine {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}

	router := gin.New()
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		deps.Logger.Error("panic recovered", "error", fmt.Sprint(recovered))
		respondError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}))
	router.Use(requestLogger(deps.Logger))

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
	})

	router.GET("/healthz", healthHandler)
	router.GET("/readyz", readinessHandler(deps.DB))

	handler := &linkHandler{store: deps.Links, logger: deps.Logger}
	api := router.Group("/api/v1")
	api.Use(requireUserID())

	linksGroup := api.Group("/links")
	linksGroup.POST("", handler.create)
	linksGroup.GET("", handler.list)
	linksGroup.GET("/:id", handler.get)
	linksGroup.PATCH("/:id", handler.update)
	linksGroup.DELETE("/:id", handler.delete)
	linksGroup.GET("/:id/logs", handler.listLogs)

	return router
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		logger.Info(
			"http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
		)
	}
}
