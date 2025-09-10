package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var once = sync.Once{}

type Config struct {
	GrpcPort    int    `envconfig:"GRPC_PORT" default:"9092"`
	LoggerLevel string `envconfig:"LEVEL" default:"INFO"`
}

func MustLoad() (cfg Config) {
	err := Load(&cfg)
	if err != nil {
		panic(err)
	}

	return cfg
}

func Load(cfg interface{}) (err error) {
	exec, _ := os.Executable()
	dir := filepath.Dir(exec)

	file := ".env"

	once.Do(func() {
		err = overload(dir, file)
		if err != nil {
			return
		}

		env := os.Getenv("ENVIRONMENT")
		if len(env) == 0 {
			env = "LOCAL"
		}

		file = "." + strings.ToLower(env) + ".env"

		err = overload(dir, file)
		if err != nil {
			return
		}
	})

	if err != nil {
		return err
	}

	err = envconfig.Process("", cfg)

	return err
}

func overload(dir, file string) error {
	err := godotenv.Overload(filepath.Join(dir, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}
