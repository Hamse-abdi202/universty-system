package routes

import (
	"github.com/gin-gonic/gin"

	"university-system/handler"
	"university-system/infra"
	"university-system/middleware"
)

func RegisterRoutes(r *gin.Engine, cfg infra.Config, api *handler.API) {
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/api/auth/login", api.Login)
	r.POST("/api/auth/refresh", api.Refresh)

	protected := r.Group("/api")
	protected.Use(middleware.Auth(cfg.JWTSecret))
	protected.GET("/auth/me", api.Me)
	protected.POST("/auth/logout", api.Logout)
	protected.GET("/dashboard", api.Dashboard)
	protected.GET("/faculties", api.Faculties)
	protected.GET("/departments", api.Departments)
	protected.GET("/courses", api.Courses)
	protected.GET("/students", api.Students)

	admin := protected.Group("/")
	admin.Use(middleware.Roles("SUPER_ADMIN", "ADMIN", "REGISTRAR"))
	admin.POST("/users", api.Register)
	admin.POST("/faculties", api.CreateFaculty)
	admin.POST("/departments", api.CreateDepartment)
	admin.POST("/courses", api.CreateCourse)
	admin.POST("/students", api.CreateStudent)
}
