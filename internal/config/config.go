package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	RateLimitPerSecond int
	BlockTimeSeconds   int
	TokenRateLimits    map[string]TokenLimit
	RedisHost          string
	RedisPort          string
	RedisPassword      string
	RedisDB            int
	ServerPort         string
}

type TokenLimit struct {
	RateLimit int
	BlockTime int
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		// Não é um erro fatal se o .env não existir
	}

	config := &Config{
		RateLimitPerSecond: getEnvAsInt("RATE_LIMIT_PER_SECOND", 10),
		BlockTimeSeconds:   getEnvAsInt("RATE_LIMIT_BLOCK_TIME_SECONDS", 300),
		RedisHost:          getEnv("REDIS_HOST", "localhost"),
		RedisPort:          getEnv("REDIS_PORT", "6379"),
		RedisPassword:      getEnv("REDIS_PASSWORD", ""),
		RedisDB:            getEnvAsInt("REDIS_DB", 0),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		TokenRateLimits:    make(map[string]TokenLimit),
	}

	// Parse token rate limits
	tokenRateLimits := getEnv("TOKEN_RATE_LIMITS", "")
	if tokenRateLimits != "" {
		config.parseTokenRateLimits(tokenRateLimits)
	}

	return config, nil
}

func (c *Config) parseTokenRateLimits(tokenRateLimits string) {
	tokens := strings.Split(tokenRateLimits, ",")
	for _, token := range tokens {
		parts := strings.Split(strings.TrimSpace(token), ":")
		if len(parts) == 3 {
			rateLimit, err1 := strconv.Atoi(parts[1])
			blockTime, err2 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil {
				c.TokenRateLimits[parts[0]] = TokenLimit{
					RateLimit: rateLimit,
					BlockTime: blockTime,
				}
			}
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func (c *Config) GetRateLimitForToken(token string) (int, time.Duration) {
	if limit, exists := c.TokenRateLimits[token]; exists {
		return limit.RateLimit, time.Duration(limit.BlockTime) * time.Second
	}
	return c.RateLimitPerSecond, time.Duration(c.BlockTimeSeconds) * time.Second
}
