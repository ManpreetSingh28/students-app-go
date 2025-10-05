package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Host    string `yaml:"host" env:"HTTP_SERVER_HOST" default:"localhost"`
	Port    int    `yaml:"port" env:"HTTP_SERVER_PORT" default:"8080"`
	Address string `yaml:"address" env:"HTTP_SERVER_ADDRESS"`
}

type Config struct {
	Env             string     `yaml:"env" env:"APP_ENV" required:"true" default:"development"`
	StoragePath     string     `yaml:"storage_path" env:"STORAGE_PATH" required:"true"`
	PostgresConnStr string     `yaml:"postgres_conn_str" env:"POSTGRES_CONN_STR" required:"true"`
	HTTPServer      HTTPServer `yaml:"http_server" envPrefix:"HTTP_SERVER_" required:"true"`
}

func LoadConfig() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" {
		flags := flag.String("config", "", "Path to configuration file")
		flag.Parse()

		configPath = *flags
		if configPath == "" {
			log.Fatal("Config path not set. Please set CONFIG_PATH environment variable or use --config flag.")
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Config file does not exist at path: %s", configPath)
	}

	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Error processing config: %s", err.Error())
	}

	return &cfg
}
