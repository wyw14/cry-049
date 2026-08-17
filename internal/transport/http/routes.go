package http

import (
	"time"

	"github.com/cry049/pattern-platform/internal/middleware"
	"github.com/cry049/pattern-platform/internal/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func NewRouter(c *service.Container, logger *zap.Logger, corsOrigins []string, frontendDist string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.StructuredLogger(logger))
	r.Use(middleware.SecurityHeaders())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-User-ID", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.ActorResolver(c.Stores.Users))

	h := NewHandler(c)

	api := r.Group("/api/v1")
	{
		api.GET("/healthz", h.Healthz)
		api.GET("/readyz", h.Readyz)

		api.GET("/users", h.ListUsers)

		api.GET("/sources", h.ListSources)
		api.POST("/sources", h.CreateSource)
		api.GET("/sources/:id", h.GetSource)
		api.POST("/sources/:id/confirm", h.ConfirmSource)
		api.POST("/sources/:id/reject", h.RejectSource)

		api.GET("/assets", h.ListAssets)
		api.POST("/assets", h.UploadAsset)
		api.GET("/assets/search", h.SearchSimilarAssets)
		api.GET("/assets/:id", h.GetAsset)
		api.PATCH("/assets/:id/colors", h.OverrideColors)
		api.POST("/assets/:id/activate", h.ActivateAsset)
		api.POST("/assets/:id/deprecate", h.DeprecateAsset)
		api.POST("/assets/:id/merge", h.MergeAsset)
		api.POST("/assets/:id/replace", h.ReplaceAsset)
		api.GET("/assets/:id/history", h.AssetHistory)

		api.GET("/color-cards", h.ListColorCards)
		api.POST("/color-cards", h.CreateColorCard)
		api.GET("/color-cards/:id", h.GetColorCard)
		api.PATCH("/color-cards/:id", h.UpdateColorCard)
		api.DELETE("/color-cards/:id", h.DeleteColorCard)

		api.GET("/schemes", h.ListSchemes)
		api.POST("/schemes", h.CreateScheme)
		api.GET("/schemes/:id", h.GetScheme)
		api.POST("/schemes/:id/assets", h.AddSchemeAsset)
		api.DELETE("/schemes/:id/assets/:asset_id", h.RemoveSchemeAsset)
		api.POST("/schemes/:id/submit", h.SubmitScheme)
		api.POST("/schemes/:id/approve", h.ApproveScheme)
		api.POST("/schemes/:id/reject", h.RejectScheme)
		api.POST("/schemes/:id/archive", h.ArchiveScheme)
		api.POST("/schemes/:id/favorite", h.ToggleFavoriteScheme)

		api.GET("/exports", h.ListExports)
		api.POST("/exports", h.CreateExport)
		api.GET("/exports/:id", h.GetExport)
		api.POST("/exports/:id/approve", h.ApproveExport)
		api.POST("/exports/:id/reject", h.RejectExport)
		api.POST("/exports/:id/issue", h.IssueExport)
		api.POST("/exports/:id/revoke", h.RevokeExport)

		api.GET("/risks", h.ListRisks)
		api.POST("/risks/:id/resolve", h.ResolveRisk)

		api.GET("/audit", h.ListAudit)
	}

	// Optionally serve the built Vue SPA if a dist directory was provided.
	if frontendDist != "" {
		r.NoRoute(NewFrontendHandler(frontendDist))
	}

	return r
}
