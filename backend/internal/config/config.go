package config

import (
    "log"
    "os"
    "strconv"

    "github.com/joho/godotenv"
)

type Config struct {
    Port            string
    Env             string
    DBHost          string
    DBPort          string
    DBUser          string
    DBPassword      string
    DBName          string
    JWTSecret       string
    JWTExpireHours  int
}

var AppConfig *Config

func Load() *Config {
    // 加载 .env 文件
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }

    expireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))

    AppConfig = &Config{
        Port:           getEnv("PORT", "8080"),
        Env:            getEnv("ENV", "development"),
        DBHost:         getEnv("DB_HOST", "127.0.0.1"),
        DBPort:         getEnv("DB_PORT", "2881"),
        DBUser:         getEnv("DB_USER", "root"),
        DBPassword:     getEnv("DB_PASSWORD", ""),
        DBName:         getEnv("DB_NAME", "staffing_system"),
        JWTSecret:      getEnv("JWT_SECRET", "default-secret-key"),
        JWTExpireHours: expireHours,
    }

    return AppConfig
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}