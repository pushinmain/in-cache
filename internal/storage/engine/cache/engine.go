package cache

import (
	"context"
	"hash/fnv"

	"go.uber.org/zap"
)

type Engine struct {
	partitions []*hmap
	logger     *zap.Logger
}

func NewEngine(partitions []*hmap, logger *zap.Logger) *Engine {
	return &Engine{
		partitions: partitions,
		logger:     logger,
	}
}

func (e *Engine) Set(ctx context.Context, key, value string) {
	partitionIdx := 0
	if len(e.partitions) > 1 {
		partitionIdx = e.partitionIdx(key)
	}

	partition := e.partitions[partitionIdx]
	partition.Set(key, value)
}

func (e *Engine) Get(ctx context.Context, key string) (string, bool) {
	partitionIdx := 0
	if len(e.partitions) > 1 {
		partitionIdx = e.partitionIdx(key)
	}

	partition := e.partitions[partitionIdx]
	value, found := partition.Get(key)

	return value, found
}

func (e *Engine) Del(ctx context.Context, key string) {
	partitionIdx := 0
	if len(e.partitions) > 1 {
		partitionIdx = e.partitionIdx(key)
	}

	partition := e.partitions[partitionIdx]
	partition.Delete(key)

}

func (e *Engine) partitionIdx(key string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum32()) % len(e.partitions)
}
