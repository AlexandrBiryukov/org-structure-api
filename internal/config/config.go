package config

import "os"

type Config struct {
	HTTPAddr string
	DSN      string
}

func FromEnv() Config {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=org port=5432 sslmode=disable"
	}

	return Config{HTTPAddr: addr, DSN: dsn}
}
