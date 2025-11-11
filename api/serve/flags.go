package main

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
	flag "github.com/spf13/pflag"
)

type Config struct {
	Port     uint16
	Database struct {
		Host     string
		Port     uint16
		Username string
		Password string
		Database string
	}
	Rabbit struct {
		Host     string
		Port     uint16
		Username string
		Password string
	}
}

var config Config = Config{
	Port: 8000,
}

func parseFlags() {
	flag.Uint16Var(&config.Port, "port", 8000, "Port to listen to")
	flag.Parse()
}

func parseEnv() {
	err := godotenv.Load()
	if err != nil {
		// No .env file, load defaults
		makeEnvDefaults()
		return
	}

	// Database
	config.Database.Host = os.Getenv("DB_HOST")
	if config.Database.Host == "" {
		config.Database.Host = "database"
	}
	portString := os.Getenv("DB_PORT")
	if portString != "" {
		val, err := strconv.ParseUint(portString, 10, 64)
		if err == nil {
			config.Database.Port = uint16(val)
		} else {
			config.Database.Port = 5432
		}
	} else {
		config.Database.Port = 5432
	}
	config.Database.Username = os.Getenv("DB_USERNAME")
	if config.Database.Username == "" {
		config.Database.Username = "root"
	}
	config.Database.Password = os.Getenv("DB_PASSWORD")
	if config.Database.Password == "" {
		config.Database.Password = "password"
	}
	config.Database.Database = os.Getenv("DB_DATABASE")
	if config.Database.Database == "" {
		config.Database.Database = "database"
	}

	// RabbitMQ (for testing generation only)
	config.Rabbit.Host = os.Getenv("RABBIT_HOST")
	if config.Rabbit.Host == "" {
		config.Rabbit.Host = "rabbit"
	}
	portString = os.Getenv("RABBIT_PORT")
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
	//
	config.Database.Host = "database"
	config.Database.Port = 5432
	config.Database.Username = "root"
	config.Database.Password = "password"
	config.Database.Database = "database"
	//
	config.Rabbit.Host = "rabbit"
	config.Rabbit.Port = 5672
	config.Rabbit.Username = "guest"
	config.Rabbit.Password = "guest"
}
