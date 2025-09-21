package delivery

import (
	"denormalizationService/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type DenormHandler struct {
	service *service.DenormService
}

func NewDenormHandler(s *service.DenormService) *DenormHandler {
	return &DenormHandler{service: s}
}

// GET /users/:id/posts
func (h *DenormHandler) GetUserWithPosts(c *gin.Context) {
	userID := c.Param("id")

	user, err := h.service.GetUserWithPosts(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GET /posts?page=1&limit=10
func (h *DenormHandler) GetAllPostsWithUsers(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	posts, err := h.service.GetAllPostsWithUsers(c.Request.Context(), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, posts)
}
