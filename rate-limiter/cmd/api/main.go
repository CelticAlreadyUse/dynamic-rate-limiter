package main

import (
	"fmt"
	"rate-limiter-doitpay/config"
	"rate-limiter-doitpay/pkg/validator"

	"github.com/spf13/viper"
)
func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig.Viper)
	validate := validator.NewValidator()
	app := config.NewGin(viperConfig.Viper)

	webPort := viperConfig.GetInt("WEB_PORT")
	if webPort == 0 {
		webPort = 8080
	}
	redisClient, err := config.NewRedisClient(
		viperConfig.GetString("REDIS_ADDR"),
		viper.GetString("REDIS_PASSWORD"),
		0,
	)
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	config.Bootstrap(&config.BootstrapConfig{
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
		Redis: redisClient,
	})
	
	if err := app.Run(fmt.Sprintf(":%d", webPort)); err != nil {
		log.Fatalf(" Failed to start server: %v", err)
	}
}
