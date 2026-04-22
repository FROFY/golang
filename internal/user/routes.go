package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *UserHandler) {
	r.POST("/users", h.Create)
	r.GET("/users", h.GetAllWithFilters)
	r.GET("/users/:id", h.GetByID)
}
