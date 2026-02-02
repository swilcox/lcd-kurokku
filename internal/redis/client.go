package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps the Redis client with connection handling
type Client struct {
	client  *redis.Client
	address string
	opts    *redis.Options
	mu      sync.RWMutex
}

// NewClient creates a new Redis client wrapper
func NewClient(address, password string, db int) *Client {
	opts := &redis.Options{
		Addr:         address,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	return &Client{
		address: address,
		opts:    opts,
		client:  redis.NewClient(opts),
	}
}

// Connect establishes a connection to Redis
func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client == nil {
		c.client = redis.NewClient(c.opts)
	}

	// Test the connection
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis at %s: %w", c.address, err)
	}

	return nil
}

// IsConnected checks if the client is connected
func (c *Client) IsConnected(ctx context.Context) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return false
	}

	return c.client.Ping(ctx).Err() == nil
}

// Get retrieves a string value from Redis
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return "", fmt.Errorf("redis client not connected")
	}

	return c.client.Get(ctx, key).Result()
}

// Set stores a string value in Redis
func (c *Client) Set(ctx context.Context, key, value string, expiration time.Duration) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return fmt.Errorf("redis client not connected")
	}

	return c.client.Set(ctx, key, value, expiration).Err()
}

// Exists checks if a key exists in Redis
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return false, fmt.Errorf("redis client not connected")
	}

	result, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return result > 0, nil
}

// Subscribe creates a pub/sub subscription
func (c *Client) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return nil
	}

	return c.client.Subscribe(ctx, channels...)
}

// Publish sends a message to a channel
func (c *Client) Publish(ctx context.Context, channel, message string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.client == nil {
		return fmt.Errorf("redis client not connected")
	}

	return c.client.Publish(ctx, channel, message).Err()
}

// GetRaw returns the underlying redis.Client for advanced operations
func (c *Client) GetRaw() *redis.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.client
}

// Close closes the Redis connection
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil {
		err := c.client.Close()
		c.client = nil
		return err
	}

	return nil
}
