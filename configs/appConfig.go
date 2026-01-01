package configs

import (
	"errors"
	"os"
)

// Application configuration settings will go here
type Config struct {
	port string
}

func SetupEnv() (config Config, err error) {
	var appConfig Config
	httpPort := os.Getenv("HTTP_PORT")
	if len(httpPort) < 1 {
		return Config{}, errors.New("HTTP_PORT not set in environment variables")
	}
	appConfig = Config{
		port: httpPort,
	}
	return appConfig, nil
}
