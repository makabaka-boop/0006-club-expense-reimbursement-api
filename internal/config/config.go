package config

import "os"

type Config struct {
	Addr       string
	DSN        string
	RunMigrate bool
}

func Load() Config {
	cfg := Config{
		Addr:       getenv("SERVER_ADDR", ":8080"),
		DSN:        getenv("DB_DSN", "root:root@tcp(127.0.0.1:3306)/club_reimbursement?parseTime=true&charset=utf8mb4&loc=Local"),
		RunMigrate: getenv("DB_AUTO_MIGRATE", "true") == "true",
	}
	return cfg
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
