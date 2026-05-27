package db

import (
    "database/sql"
    "fmt"
    "log"
    "time"

    "staffing-system/internal/config"

    _ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitOceanBase(cfg *config.Config) *sql.DB {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        cfg.DBUser,
        cfg.DBPassword,
        cfg.DBHost,
        cfg.DBPort,
        cfg.DBName,
    )

    var err error
    DB, err = sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal("Failed to connect to OceanBase:", err)
    }

    DB.SetMaxOpenConns(25)
    DB.SetMaxIdleConns(10)
    DB.SetConnMaxLifetime(5 * time.Minute)

    if err := DB.Ping(); err != nil {
        log.Fatal("Failed to ping OceanBase:", err)
    }

    log.Println("Successfully connected to OceanBase")
    return DB
}

func GetDB() *sql.DB {
    return DB
}