package service

import (
	"context"
	"denormalizationService/internal/config"
	"denormalizationService/internal/model"
	"denormalizationService/internal/repository"
	userpb "denormalizationService/proto"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"time"
)

const (
	cacheTTL = 5 * time.Minute
)

type DenormService struct {
	repo       *repository.RedisRepo
	config     *config.Config
	client     *http.Client
	userClient userpb.UserServiceClient
}

func NewDenormService(r *repository.RedisRepo, userClient userpb.UserServiceClient, cfg *config.Config) *DenormService {
	return &DenormService{
		repo:       r,
		config:     cfg,
		client:     &http.Client{Timeout: 10 * time.Second},
		userClient: userClient,
	}
}

// Get a user with posts (from Redis or from services)
func (s *DenormService) GetUserWithPosts(ctx context.Context, userID string) (*model.UserWithPosts, error) {
	// 1. Check in cache
	resp, err := s.repo.GetUserWithPosts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("redis get user: %w", err)
	}
	if resp != nil {
		return resp, nil
	}

	// 2. Fetch from user-service
	user, err := s.fetchUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch user: %w", err)
	}

	// 3. Fetch posts from post-service
	posts, err := s.fetchPosts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch posts: %w", err)
	}

	resp.User = *user
	resp.Posts = posts

	if err := s.repo.SaveUser(ctx, user, cacheTTL); err != nil {
		return nil, fmt.Errorf("save user to redis: %w", err)
	}

	return resp, nil
}

// --- Helpers ---

// fetchUser now uses gRPC instead of HTTP
func (s *DenormService) fetchUser(ctx context.Context, userID string) (*model.User, error) {
	resp, err := s.userClient.GetUser(ctx, &userpb.GetUserRequest{UserId: userID})
	if err != nil {
		return nil, fmt.Errorf("grpc GetUser failed: %w", err)
	}

	dob := resp.GetDateOfBirth().AsTime()
	userUUID, err := uuid.Parse(resp.GetId())
	if err != nil {
		return nil, fmt.Errorf("userUUID parse failed: %w", err)
	}

	// map from proto.User to your denormService model.User
	user := &model.User{
		ID:              userUUID,
		CreatedAt:       resp.GetCreatedAt().AsTime(),
		UpdatedAt:       resp.GetUpdatedAt().AsTime(),
		Email:           resp.GetEmail(),
		Firstname:       resp.GetFirstname(),
		Lastname:        resp.GetLastname(),
		About:           resp.GetAbout(),
		DateOfBirth:     &dob,
		AvatarURL:       resp.GetAvatarUrl(),
		Gender:          resp.GetGender(),
		Location:        resp.GetLocation(),
		Socials:         resp.GetSocials(),
		NeedsCompletion: resp.GetNeedsCompletion(),
	}

	// DeletedAt is optional
	if resp.DeletedAt != nil {
		t := resp.DeletedAt.AsTime()
		user.DeletedAt = &t
	}

	return user, nil
}

func (s *DenormService) GetAllPostsWithUsers(ctx context.Context, page, limit int) ([]model.PostWithUser, error) {
	// 1. Fetch posts from post-service with pagination
	posts, err := s.fetchPostsPaginated(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch paginated posts: %w", err)
	}

	var postsWithUsers []model.PostWithUser
	for _, post := range posts {
		// 2. For each post, fetch the user from user-service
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
