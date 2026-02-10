package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type viperConfig struct {
	*viper.Viper
}

func NewViper() *viperConfig {
	config := viper.New()

	config.SetConfigName(".env")
	config.SetConfigType("env")

	config.AddConfigPath("./")
	config.AddConfigPath("./../")
	config.AddConfigPath("/root/")  

	config.AutomaticEnv()
	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(config)

	if err := config.ReadInConfig(); err != nil {
		log.Printf(".env file not found, continuing with environment variables only: %v", err)
	}

	return &viperConfig{Viper: config}
}

func setDefaults(config *viper.Viper) {
	config.SetDefault("REQUESTS_PER_WINDOW", 100)
	config.SetDefault("WINDOW_SIZE_SECONDS", 60)
	config.SetDefault("BURST_SIZE", 10)
	config.SetDefault("RATE_LIMIT_PREFIX", "ratelimit")
	config.SetDefault("RATE_LIMIT_ALGORITHM", "token_bucket")
	config.SetDefault("REDIS_ADDR", "localhost:6379")
	config.SetDefault("APP_ENV", "development")
	config.SetDefault("LOG_LEVEL", "info")
	config.SetDefault("LOG_JSON", false)
}

func (c *viperConfig) REQUESTPERWINDOW() int64 {
	return c.GetInt64("REQUESTS_PER_WINDOW")
}

func (c *viperConfig) WINDOWSIZESECONDS() int64 {
	return c.GetInt64("WINDOW_SIZE_SECONDS")
}

func (c *viperConfig) BURSTSIZE() int64 {
	return c.GetInt64("BURST_SIZE")
}

func (c *viperConfig) RATELIMITPREFIX() string {
	return c.GetString("RATE_LIMIT_PREFIX")
}

func (c *viperConfig) ALGORITHM() string {
	return c.GetString("RATE_LIMIT_ALGORITHM")
}

func (c *viperConfig) Validate() error {
	if c.WINDOWSIZESECONDS() <= 0 {
		log.Printf("WARNING: WINDOW_SIZE_SECONDS is %d, using default 60", c.WINDOWSIZESECONDS())
	}
	if c.REQUESTPERWINDOW() <= 0 {
		log.Printf("WARNING: REQUESTS_PER_WINDOW is %d, using default 100", c.REQUESTPERWINDOW())
	}
	if c.BURSTSIZE() < 0 {
		log.Printf("WARNING: BURST_SIZE is %d, using default 10", c.BURSTSIZE())
	}
	return nil
}