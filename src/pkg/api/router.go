package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the Gin router with API routes.
func SetupRouter(h *Handlers) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		// Workflow routes
		api.POST("/workflows", h.RegisterWorkflow)
		api.GET("/workflows", h.ListWorkflows)
		api.GET("/workflows/:id", h.GetWorkflow)
		api.POST("/workflows/:id/execute", h.ExecuteWorkflow)

		// Execution routes
		api.GET("/executions/:id", h.GetExecution)

		// Plugin routes
		api.GET("/plugins", h.GetPlugins)
	}

	return r
}
