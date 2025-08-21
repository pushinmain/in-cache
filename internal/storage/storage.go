package storage

import (
	"fmt"
	"hash/fnv"

	"go.uber.org/zap"
)

type InMemoryStorer interface {
	Set(key, value string) error
	Get(key string) (value string, err error)
	Delete(key string) error
}

type InMemoryStore struct {
	hashMap *hmap
	logger  *zap.Logger
}

// hmap represents simplified robin hood hashmap implementation.
// Every element stores its "probe distance" - how far it is from its ideal hash position.
// When inserting, if we find an element with a smaller distance,
// we swap and continue inserting the displaced element.
type hmap struct {
	buckets []bucket
	size    int
	count   int
	deleted int
}

type bucket struct {
	key      string
	value    string // store just text now, switch to interfaces{} or generics later
	distance int
	deleted  bool
}

func NewHashMap(initSize int) *hmap {
	return &hmap{
		buckets: make([]bucket, initSize),
		size:    initSize,
		count:   0,
		deleted: 0,
	}
}

func NewInMemoryStore(hmapSize int, logger *zap.Logger) *InMemoryStore {
	return &InMemoryStore{
		hashMap: NewHashMap(hmapSize),
		logger:  logger,
	}
}

func (s *InMemoryStore) Set(key, value string) {
	s.logger.Info("setting new key-value pair incache")
	s.hashMap.Set(key, value)
	s.logger.Info("key-value all set")
}

func (s *InMemoryStore) Get(key string) (value string, err error) {
	s.logger.Info("retrieving key from incache")
	value, ok := s.hashMap.Get(key)
	if !ok || value == "" {
		s.logger.Error("could not find the key, sry")
		return "", fmt.Errorf("key not found")
	}
	return value, nil
}

func (s *InMemoryStore) Delete(key string) error {
	s.logger.Info("deleteing the key from incache")
	ok := s.hashMap.Delete(key)
	if !ok {
		s.logger.Error("key not deleted")
		return fmt.Errorf("key not found")
	}
	return nil
}

// robin hood algorithm
func (rh *hmap) Set(key, value string) {
	if float64(rh.count+rh.deleted)/float64(rh.size) > 0.7 {
		rh.resize()
	}

	index := int(hash(key) % uint32(rh.size))
	distance := 0

	b := bucket{
		key:      key,
		value:    value,
		distance: distance,
		deleted:  false,
	}

	for {
		current := &rh.buckets[index]

		if current.key == "" || current.deleted {
			if current.deleted {
				rh.deleted--
			} else {
				rh.count++
			}
			*current = b
			return
		}

		if current.key == key {
			current.value = value
			return
		}

		if current.distance < distance {
			b, *current = *current, b
		}

		index = (index + 1) % rh.size
		distance++
		b.distance = distance
	}
}

// robin hood hashing is efficient for missing keys
func (rh *hmap) Get(key string) (string, bool) {
	index := int(hash(key) % uint32(rh.size))
	distance := 0

	for distance < rh.size {
		current := &rh.buckets[index]

		if current.key == "" {
			return "", false
		}

		if current.key == key && !current.deleted {
			return current.value, true
		}

		if current.distance < distance {
			return "", false
		}

		index = (index + 1) % rh.size
		distance++
	}
	return "", false
}

func (rh *hmap) Delete(key string) bool {
	index := int(hash(key) % uint32(rh.size))
	distance := 0

	for distance < rh.size {
		current := &rh.buckets[index]

		if current.key == "" {
			return false
		}

		if current.key == key && !current.deleted {
			current.deleted = true
			rh.deleted++
			return true
		}

		if current.distance < distance {
			return false
		}

		index = (index + 1) % rh.size
		distance++
	}

	return false

}

func (rh *hmap) Size() int {
	return rh.count
}

func (rh *hmap) resize() {
	oldbuckets := rh.buckets
	rh.size *= 2
	rh.buckets = make([]bucket, rh.size)
	rh.count = 0
	rh.deleted = 0

	for _, entry := range oldbuckets {
		if entry.key != "" && !entry.deleted {
			rh.Set(entry.key, entry.value)
		}
	}
}

func hash(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}
