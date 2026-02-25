package routes

import (
	"data-connectors/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the API routes
func SetupRoutes(router *gin.Engine) {
	// API v1 group
	api := router.Group("/api")
	{
		// Student routes
		students := api.Group("/students")
		{
			students.POST("", handlers.AddStudent)          // POST /api/students
			students.GET("", handlers.GetStudents)          // GET /api/students
			students.DELETE("/:id", handlers.DeleteStudent) //DELETE /api/students
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
}
