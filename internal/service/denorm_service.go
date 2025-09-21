package service

import (
	"context"
	"denormalizationService/internal/config"
	"denormalizationService/internal/model"
	"denormalizationService/internal/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	cacheTTL = 5 * time.Minute
)

type DenormService struct {
	repo   *repository.RedisRepo
	config *config.Config
	client *http.Client
}

func NewDenormService(r *repository.RedisRepo, cfg *config.Config) *DenormService {
	return &DenormService{
		repo:   r,
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Получить пользователя с постами (из Redis или из сервисов)
func (s *DenormService) GetUserWithPosts(ctx context.Context, userID string) (*model.UserWithPosts, error) {
	// 1. Проверяем в кэше
	resp, err := s.repo.GetUserWithPosts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("redis get user: %w", err)
	}
	if resp != nil {
		return resp, nil
	}

	// 2. Тянем из user-service
	user, err := s.fetchUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch user: %w", err)
	}

	// 3. Тянем посты из post-service
	posts, err := s.fetchPosts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch posts: %w", err)
	}

	resp.User = *user
	resp.Posts = posts

	// 4. Сохраняем в Redis
	if err := s.repo.SaveUser(ctx, user, cacheTTL); err != nil {
		return nil, fmt.Errorf("save user to redis: %w", err)
	}

	return resp, nil
}

// --- вспомогательные методы ---

func (s *DenormService) fetchUser(ctx context.Context, userID string) (*model.User, error) {
	url := fmt.Sprintf("%s/users/%s", s.config.UserServiceURL, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	var user model.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("decode user: %w", err)
	}

	return &user, nil
}

// Получить все посты с пользователями (с пагинацией)
func (s *DenormService) GetAllPostsWithUsers(ctx context.Context, page, limit int) ([]model.PostWithUser, error) {
	// 1. Тянем посты из post-service с пагинацией
	posts, err := s.fetchPostsPaginated(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch paginated posts: %w", err)
	}

	var postsWithUsers []model.PostWithUser
	for _, post := range posts {
		// 2. Для каждого поста тянем пользователя из user-service
		user, err := s.fetchUser(ctx, post.UserID.String())
		if err != nil {
			// Log the error but continue processing other posts
			fmt.Printf("Error fetching user %s for post %s: %v\n", post.UserID, post.ID, err)
			continue
		}

		postsWithUsers = append(postsWithUsers, model.PostWithUser{
			Post: post,
			User: *user,
		})
	}

	// 3. Сохраняем в Redis (опционально, если нужно кэшировать все посты с пользователями)
	// For simplicity, not caching paginated results directly here, but individual users/posts are cached.

	return postsWithUsers, nil
}

func (s *DenormService) fetchPosts(ctx context.Context, userID string) ([]model.Post, error) {
	url := fmt.Sprintf("%s/posts/user/%s", s.config.PostServiceURL, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	var posts []model.Post
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, fmt.Errorf("decode posts: %w", err)
	}

	return posts, nil
}

func (s *DenormService) fetchPostsPaginated(ctx context.Context, page, limit int) ([]model.Post, error) {
	url := fmt.Sprintf("%s/posts?page=%d&limit=%d", s.config.PostServiceURL, page, limit)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	var posts []model.Post
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, fmt.Errorf("decode posts: %w", err)
	}

	return posts, nil
}
