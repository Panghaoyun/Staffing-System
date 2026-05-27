package main

import (
    "log"
    "net/http"

    "staffing-system/internal/config"
    "staffing-system/internal/handler/rest"
    "staffing-system/internal/router"
    "staffing-system/pkg/db"
)

func main() {
    // 加载配置
    cfg := config.Load()

    // 连接数据库
    db.InitOceanBase(cfg)
    defer db.GetDB().Close()

    // 初始化 handlers
    userHandler := rest.NewUserHandler()
    dailyHandler := rest.NewDailyReportHandler()
    weeklyHandler := rest.NewWeeklyReportHandler()
    clockHandler := rest.NewClockHandler()
    projectClockHandler := rest.NewProjectClockHandler()
    resourceHandler := rest.NewResourceHandler()

    // 创建路由
    r := router.NewRestRouter(
        userHandler,
        dailyHandler,
        weeklyHandler,
        clockHandler,
        projectClockHandler,
        resourceHandler,
    )

    // 启动服务器
    addr := ":" + cfg.Port
    log.Printf("Staffing System server starting on %s", addr)
    log.Printf("Environment: %s", cfg.Env)

    if err := http.ListenAndServe(addr, r); err != nil {
        log.Fatal("Server failed to start:", err)
    }
}