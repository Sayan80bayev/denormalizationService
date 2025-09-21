package repository

import (
	"context"
	"denormalizationService/internal/model"
	"encoding/json"
	"fmt"
	"github.com/Sayan80bayev/go-project/pkg/caching"
	"time"
)

// Константы для ключей в Redis
const (
	UserKeyPrefix = "user:"
	PostKeyPrefix = "post:"
	UserUpdatesCh = "user_updates"
)

type RedisRepo struct {
	cache caching.CacheService
}

func NewRedisRepository(cache caching.CacheService) *RedisRepo {
	return &RedisRepo{cache: cache}
}

// --- UserWithPosts ---

func (r *RedisRepo) SaveUser(ctx context.Context, user *model.User, ttl time.Duration) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}
	key := UserKey(user.ID.String())
	return r.cache.Set(ctx, key, data, ttl)
}

func (r *RedisRepo) GetUser(ctx context.Context, userID string) (*model.User, error) {
	key := UserKey(userID)
	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // not found
	}

	var user model.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, nil
}

func (r *RedisRepo) GetUserWithPosts(ctx context.Context, userID string) (*model.UserWithPosts, error) {
	key := UserKey(userID)
	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // not found
	}

	var user model.UserWithPosts
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, nil
}

func (r *RedisRepo) DeleteUser(ctx context.Context, userID string) error {
	key := UserKey(userID)
	return r.cache.Delete(ctx, key)
}

// --- PostRead ---

func (r *RedisRepo) SavePost(ctx context.Context, post *model.Post, ttl time.Duration) error {
	data, err := json.Marshal(post)
	if err != nil {
		return fmt.Errorf("marshal post: %w", err)
	}
	key := PostKey(post.ID.String())
	return r.cache.Set(ctx, key, data, ttl)
}

func (r *RedisRepo) GetPost(ctx context.Context, postID string) (*model.Post, error) {
	key := PostKey(postID)
	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // not found
	}

	var post model.Post
	if err := json.Unmarshal([]byte(data), &post); err != nil {
		return nil, fmt.Errorf("unmarshal post: %w", err)
	}
	return &post, nil
}

func (r *RedisRepo) DeletePost(ctx context.Context, postID string) error {
	key := PostKey(postID)
	return r.cache.Delete(ctx, key)
}

// --- Pub/Sub для событий ---

//func (r *RedisRepo) PublishUserUpdated(ctx context.Context, user *model.UserWithPosts) error {
//	data, err := json.Marshal(user)
//	if err != nil {
//		return fmt.Errorf("marshal user for pubsub: %w", err)
//	}
//	return r.cache.Publish(ctx, UserUpdatesCh, string(data))
//}
//
//func (r *RedisRepo) SubscribeUserUpdates(ctx context.Context) *redis.PubSub {
//	return r.cache.Subscribe(ctx, UserUpdatesCh)
//}

// --- Helpers для ключей ---

func UserKey(userID string) string {
	return fmt.Sprintf("%s%s", UserKeyPrefix, userID)
}

func PostKey(postID string) string {
	return fmt.Sprintf("%s%s", PostKeyPrefix, postID)
}
