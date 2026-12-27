package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

const (
	skillsKey        = "skills:list"
	operationTimeout = 500 * time.Millisecond
)

type Client struct {
	rdb *redis.Client
}

func NewClient(addr, username, password string, db int) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:                  addr,
		Username:              username,
		Password:              password,
		DB:                    db,
		ContextTimeoutEnabled: true,
		DialTimeout:           operationTimeout,
		ReadTimeout:           operationTimeout,
		WriteTimeout:          operationTimeout,
	})
	if err := errors.Join(redisotel.InstrumentTracing(rdb), redisotel.InstrumentMetrics(rdb)); err != nil {
		slog.Warn("Failed to instrument redis client", "error", err)
	}
	return &Client{rdb: rdb}
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

func (c *Client) GetSkills(ctx context.Context) ([]string, error) {
	raw, err := c.rdb.Get(ctx, skillsKey).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var skills []string
	if err := json.Unmarshal(raw, &skills); err != nil {
		return nil, err
	}
	return skills, nil
}

func (c *Client) SetSkills(ctx context.Context, skills []string, ttl time.Duration) error {
	raw, err := json.Marshal(skills)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, skillsKey, raw, ttl).Err()
}
