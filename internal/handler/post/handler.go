package post

import (
	"golang-tweets/internal/middleware"
	"golang-tweets/internal/service/post"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api         *gin.Engine
	validate    *validator.Validate
	postService post.PostService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, postService post.PostService) *Handler {
	return &Handler{
		api:         api,
		validate:    validate,
		postService: postService,
	}
}

func (h *Handler) RouteList(secretKey string) {
	postRoute := h.api.Group("/tweets")
	postRoute.Use(middleware.AuthMiddleware(secretKey))

	postRoute.POST("/", h.CreatePost)
	postRoute.PUT("/:post_id/update", h.UpdatePost)
	postRoute.DELETE("/:post_id/delete", h.DeletePost)
	postRoute.POST("/action", h.LikeOrUnlikePost)

	routeWithoutAuth := h.api.Group("/tweets")
	routeWithoutAuth.GET("/:post_id/detail", h.DetailPost)
	routeWithoutAuth.GET("/", h.GetAllPost)
}
