package main

import (
	"fmt"
	"golang-tweets/internal/config"
	commentHandler "golang-tweets/internal/handler/comment"
	postHandler "golang-tweets/internal/handler/post"
	userHandler "golang-tweets/internal/handler/user"
	commentRepo "golang-tweets/internal/repository/comment"
	postRepo "golang-tweets/internal/repository/post"
	userRepo "golang-tweets/internal/repository/user"
	commentService "golang-tweets/internal/service/comment"
	postService "golang-tweets/internal/service/post"
	userService "golang-tweets/internal/service/user"
	"golang-tweets/pkg/internalsql"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func main() {
	r := gin.Default()
	validate := validator.New()
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := internalsql.ConnectMySQL(cfg)
	if err != nil {
		log.Fatal(err)
	}

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	userRepo := userRepo.NewRepository(db)
	postRepo := postRepo.NewPostRepository(db)
	commentRepo := commentRepo.NewRepository(db)

	userService := userService.NewService(cfg, userRepo)
	postService := postService.NewPostService(cfg, postRepo, commentRepo)
	commentService := commentService.NewCommentService(cfg, commentRepo, postRepo)

	userHandler := userHandler.NewHandler(r, validate, userService)
	postHandler := postHandler.NewHandler(r, validate, postService)
	commentHandler := commentHandler.NewHandler(r, validate, commentService)

	userHandler.RouteList(cfg.SecretJwt)
	postHandler.RouteList(cfg.SecretJwt)
	commentHandler.RouteList(cfg.SecretJwt)

	server := fmt.Sprintf("127.0.0.1:%s", cfg.Port)
	r.Run(server)
}
