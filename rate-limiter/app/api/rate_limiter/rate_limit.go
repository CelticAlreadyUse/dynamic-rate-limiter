package ratelimiter

import (
	"time"

	"github.com/spf13/viper"
)

func LoadDefaultConfigFromEnv(v *viper.Viper) Config {
	prefix := v.GetString("RATE_LIMIT_PREFIX")
	if prefix == "" {
		prefix = "ratelimit"
	}

	return Config{
		Limit:  v.GetInt("REQUESTS_PER_WINDOW"),
		Burst:  v.GetInt("BURST_SIZE"),
		Window: time.Duration(v.GetInt("WINDOW_SIZE_SECONDS")) * time.Second,
		Prefix: prefix,
	}
}
