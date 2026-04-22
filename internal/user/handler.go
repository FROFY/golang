package user

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Create(ctx *gin.Context) {
	var req UserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"data": err.Error(),
		})
		return
	}

	user, err := h.service.Create(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"data": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"data": toResponse(user),
	})
}

func (h *UserHandler) GetAll(ctx *gin.Context) {
	users, err := h.service.GetAll(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"data": err.Error(),
		})
		return
	}

	resp := make([]UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, toResponse(&u))
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": resp,
	})

}

func (h *UserHandler) GetByID(ctx *gin.Context) {
	// Convert id to uint (you might want to add error handling here)
	userID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"data": "Invalid user ID",
		})
		return
	}
	user, err := h.service.GetByID(ctx.Request.Context(), uint(userID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"data": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"data": toResponse(&user),
	})
}

func (h *UserHandler) GetAllWithFilters(ctx *gin.Context) {
	var filters UserRequestFilter
	if err := ctx.ShouldBindQuery(&filters); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"data": err.Error(),
		})
		return
	}

	users, err := h.service.GetAllWithFilters(ctx.Request.Context(), filters)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"data": err.Error(),
		})
		return
	}

	resp := make([]UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, toResponse(&u))
	}
	ctx.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}
