package config

import (
	"flag"
	"github.com/ilyakaznacheev/cleanenv"
	"os"
	"time"
)

// Config Representation of general config
type Config struct {
	Env            string        `yaml:"env" env-default:"local"`
	DB             DBConfig      `yaml:"db" env-required:"true"`
	GRPC           GRPCConfig    `yaml:"grpc" env-required:"true"`
	MigrationsPath string        `yaml:"migrations_path"`
	TokenTTL       time.Duration `yaml:"token_ttl" env-default:"1h"`
}

// DBConfig representation part of config for DataBase connection
type DBConfig struct {
	Host     string `yaml:"host" env-required:"true"`
	Port     int    `yaml:"port" env-required:"true"`
	Username string `yaml:"username" env-required:"true"`
	Password string `yaml:"password" env-required:"true"`
	Name     string `yaml:"name" env-required:"true"`
}

// GRPCConfig representation part of config for gRPC-server params
type GRPCConfig struct {
	Port    int           `yaml:"port" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-default:"30s"`
}

// MustLoad try to load config from .yaml file. Panic if error occurred
func MustLoad() *Config {
	configPath := fetchConfigPath()
	if configPath == "" {
		panic("config path is empty")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic("config file doesn't exists: " + configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic("error during read config: " + err.Error())
	}

	return &cfg
}

// fetchConfigPath try to fetch config path from flag "config_path" or from environment variable "CONFIG_PATH".
// Returns empty string if both are empty.
func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config_path", "", "path to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH") // returns empty string if environment variable is doesn't exists
	}

	return res
}
