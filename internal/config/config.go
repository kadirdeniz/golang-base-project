package config

import (
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	API API `envPrefix:"API_"`
	DB  DB  `envPrefix:"DB_"`
	Log Log `envPrefix:"LOG_"`
}

type API struct {
	Port           uint16        `env:"PORT,required,notEmpty"`
	SwaggerEnabled bool          `env:"SWAGGER_ENABLED,required,notEmpty"`
	ReadTimeout    time.Duration `env:"READ_TIMEOUT,required,notEmpty"`
	WriteTimeout   time.Duration `env:"WRITE_TIMEOUT,required,notEmpty"`
	IdleTimeout    time.Duration `env:"IDLE_TIMEOUT,required,notEmpty"`
	RequestTimeout time.Duration `env:"REQUEST_TIMEOUT,required,notEmpty"`
}

type DB struct {
	Host             string        `env:"HOST,required,notEmpty"`
	Port             uint16        `env:"PORT,required,notEmpty"`
	User             string        `env:"USER,required,notEmpty"`
	Password         string        `env:"PASSWORD,required,notEmpty"`
	Name             string        `env:"NAME,required,notEmpty"`
	SSLMode          string        `env:"SSL_MODE,required,notEmpty"`
	MaxConns         int32         `env:"MAX_CONNS,required,notEmpty"`
	StatementTimeout time.Duration `env:"STATEMENT_TIMEOUT,required,notEmpty"`
}

type Log struct {
	Level  zapcore.Level `env:"LEVEL,required,notEmpty"`
	Format string        `env:"FORMAT,required,notEmpty"`
}

func Load() (Config, error) {
	return Parse(env.ToMap(os.Environ()))
}

func Parse(environment map[string]string) (Config, error) {
	if environment == nil {
		environment = map[string]string{}
	}

	cfg, err := env.ParseAsWithOptions[Config](env.Options{Environment: environment})
	if err != nil {
		return Config{}, err
	}

	if cfg.API.RequestTimeout <= 0 {
		return Config{}, fmt.Errorf("invalid API_REQUEST_TIMEOUT %s: must be positive", cfg.API.RequestTimeout)
	}
	if cfg.DB.StatementTimeout < time.Millisecond {
		return Config{}, fmt.Errorf("invalid DB_STATEMENT_TIMEOUT %s: must be at least 1ms", cfg.DB.StatementTimeout)
	}

	return cfg, nil
}
