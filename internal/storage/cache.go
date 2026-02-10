package storage

import (
	"encoding/json"
	"time"

	"github.com/dgraph-io/ristretto/v2"
)

type RistrettoCache struct {
	instance *ristretto.Cache[string, string]
}

func NewCacheDb() (*RistrettoCache, error) {
	cache, err := ristretto.NewCache(&ristretto.Config[string, string]{
		NumCounters: 1e7,     // number of keys to track frequency of (10M).
		MaxCost:     1 << 30, // maximum cost of cache (1GB).
		BufferItems: 64,
	})

	if err != nil {
		return nil, err
	}

	return &RistrettoCache{
		instance: cache,
	}, nil
}

func (c_db *RistrettoCache) DisposeCache() {
	c_db.instance.Close()
}

// for readeble
func (c_db *RistrettoCache) SetString(key string, value string) bool {
	return c_db.instance.SetWithTTL(key, value, 1, 1*time.Minute)
}

func (c_db *RistrettoCache) SetAccessToken(key string, value string) bool {
	return c_db.instance.SetWithTTL(key, value, 1, 15*time.Minute)
}

func (c_db *RistrettoCache) SetStruct(key string, model interface{}) bool {
	value, err := json.Marshal(model)
	if err != nil {
		return false
	}
	return c_db.instance.SetWithTTL(key, string(value), 1, 1*time.Minute)
}

func (c_db *RistrettoCache) GetStruct(key string, dest interface{}) bool {
	result, ok := c_db.instance.Get(key)
	if !ok {
		return false
	}

	err := json.Unmarshal([]byte(result), dest)
	return err != nil
}

func (c_db *RistrettoCache) SetInt() {}

// пока хз зачем
func (c_db *RistrettoCache) SetBool() {}

func (c_db *RistrettoCache) GetString(key string) (string, bool) {
	return c_db.instance.Get(key)
}
