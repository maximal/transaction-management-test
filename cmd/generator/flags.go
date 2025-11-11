package main

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Rabbit struct {
		Host     string
		Port     uint16
		Username string
		Password string
	}
}

var config Config = Config{}

func parseEnv() {
	err := godotenv.Load()
	if err != nil {
		// No .env file, load defaults
		makeEnvDefaults()
		return
	}

	config.Rabbit.Host = os.Getenv("RABBIT_HOST")
	if config.Rabbit.Host == "" {
		config.Rabbit.Host = "rabbit"
	}
	portString := os.Getenv("RABBIT_PORT")
	if portString != "" {
		val, err := strconv.ParseUint(portString, 10, 64)
		if err == nil {
			config.Rabbit.Port = uint16(val)
		} else {
			config.Rabbit.Port = 5672
		}
	} else {
		config.Rabbit.Port = 5672
	}
	config.Rabbit.Username = os.Getenv("RABBIT_USERNAME")
	if config.Rabbit.Username == "" {
		config.Rabbit.Username = "guest"
	}
	config.Rabbit.Password = os.Getenv("RABBIT_PASSWORD")
	if config.Rabbit.Password == "" {
		config.Rabbit.Password = "guest"
	}
}

func makeEnvDefaults() {
	config.Rabbit.Host = "rabbit"
	config.Rabbit.Port = 5672
	config.Rabbit.Username = "guest"
	config.Rabbit.Password = "guest"
}
