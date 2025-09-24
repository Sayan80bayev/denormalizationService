package routes

import (
	"denormalizationService/internal/bootstrap"
	"denormalizationService/internal/delivery"
	"denormalizationService/internal/repository"
	"denormalizationService/internal/service"
	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine, c *bootstrap.Container) {

	repo := repository.NewRedisRepository(c.Redis)
	s := service.NewDenormService(repo, c.UserClient, c.Config)
	h := delivery.NewDenormHandler(s)

	api := r.Group("/api/v1/read")
	{
		api.GET("/users/:id/posts", h.GetUserWithPosts)
		api.GET("/posts", h.GetAllPostsWithUsers)
	}

}
