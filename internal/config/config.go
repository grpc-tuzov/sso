package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string         `yaml:"env" env-default:"local"`
	Postgres PostgresConfig `yaml:"postgres"`
	GRPC     GrpcConfig     `yaml:"grpc"`
	TokenTTL time.Duration  `yaml:"token_ttl" env-default:"1h"`
}

type PostgresConfig struct {
	Schema      string        `yaml:"schema" env-default:"postgres"`
	User        string        `yaml:"user" env-default:"postgres"`
	Password    string        `yaml:"password" env-default:"postgres"`
	Host        string        `yaml:"host" env-default:"localhost"`
	Port        int           `yaml:"port" env-default:"5432"`
	DbName      string        `yaml:"dbname" env-default:"auth-grpc"`
	MaxOpenCons int           `yaml:"maxOpenCons" env-default:"30"`
	MaxIdleCons int           `yaml:"maxIdleCons" env-default:"30"`
	MaxIdleTime time.Duration `yaml:"maxIdleTime" env-default:"15m"`
	DbURI       string        `yaml:"-"`
	DbDSN       string        `yaml:"-"`
}

type GrpcConfig struct {
	Port    int           `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

func Load() (*Config, error) {
	path := fetchConfigPath()

	return LoadForPath(path)
}

func LoadForPath(path string) (*Config, error) {
	if path == "" {
		return nil, errors.New("config file path is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, errors.New("config file not found:" + path)
	}

	var config Config

	if err := cleanenv.ReadConfig(path, &config); err != nil {
		return nil, errors.New("read config error:" + err.Error())
	}

	config.Postgres.DbURI = fmt.Sprintf(
		"%s://%s:%s@%s:%d/%s?sslmode=disable",
		config.Postgres.Schema,
		config.Postgres.User,
		config.Postgres.Password,
		config.Postgres.Host,
		config.Postgres.Port,
		config.Postgres.DbName,
	)

	config.Postgres.DbDSN = fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.Postgres.Host,
		config.Postgres.Port,
		config.Postgres.User,
		config.Postgres.Password,
		config.Postgres.DbName,
	)

	return &config, nil
}

// fetchConfigPath fetches config path from command line flag or env var
// Priority: flag > env > empty
//
// CONFIG_PATH=./path/to/config.yaml sso
// sso --config=./path...
func fetchConfigPath() string {
	var res string

	// --config="/path/to/config.yaml"
	flag.StringVar(&res, "config", "", "config path")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}

	return res
}
