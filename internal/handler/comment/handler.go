package comment

import (
	"golang-tweets/internal/middleware"
	"golang-tweets/internal/service/comment"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api            *gin.Engine
	validate       *validator.Validate
	commentService comment.CommentService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, commentService comment.CommentService) *Handler {
	return &Handler{
		api:            api,
		validate:       validate,
		commentService: commentService,
	}
}

func (h *Handler) RouteList(secretKey string) {
	commentRoute := h.api.Group("/comment")
	commentRoute.Use(middleware.AuthMiddleware(secretKey))
	commentRoute.POST("/", h.CreateComment)
	commentRoute.POST("/action", h.LikeOrUnlikeComment)
}
