package config

import (
	"os"
	"strconv"
	"time"
)

type CacheConfig struct {
	DefaultExpiration time.Duration
	CleanupInterval   time.Duration
}

func LoadCacheConfig() CacheConfig {
	defaultExp, _ := strconv.Atoi(os.Getenv("CACHE_DEFAULT_EXPIRATION"))
	cleanup, _ := strconv.Atoi(os.Getenv("CACHE_CLEANUP_INTERVAL"))

	return CacheConfig{
		DefaultExpiration: time.Duration(defaultExp) * time.Minute,
		CleanupInterval:   time.Duration(cleanup) * time.Minute,
	}
}
