package storage

import (
	"context"
	"errors"

	"go.uber.org/zap"
)

type Engine interface {
	Set(ctx context.Context, key, value string) error
	Get(ctx context.Context, key string) (value string, err error)
	Del(ctx context.Context, key string) error
}

type Storage struct {
	engine Engine
	logger *zap.Logger
}

func NewStorage(engine Engine, generator *IDGenerator, logger *zap.Logger) *Storage {
	return &Storage{
		engine: engine,
		logger: logger,
	}
}

func (s *Storage) Set(ctx context.Context, key, value string) error {

	s.engine.Set(ctx, key, value)
	return nil
}

func (s *Storage) Del(ctx context.Context, key string) error {
	s.engine.Del(ctx, key)
	return nil
}

func (s *Storage) Get(ctx context.Context, key string) (string, error) {

	value, err := s.engine.Get(ctx, key)
	if err != nil {
		return "", errors.New("ErrorNotFound")
	}
	return value, nil
}
