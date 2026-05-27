package router

import (
    "net/http"

    "github.com/gorilla/mux"
    "staffing-system/internal/handler/rest"
    "staffing-system/internal/middleware"
)

func NewRestRouter(
    userHandler *rest.UserHandler,
    dailyHandler *rest.DailyReportHandler,
    weeklyHandler *rest.WeeklyReportHandler,
    clockHandler *rest.ClockHandler,
    projectClockHandler *rest.ProjectClockHandler,
    resourceHandler *rest.ResourceHandler,
) *mux.Router {
    r := mux.NewRouter()

    // 全局中间件
    r.Use(middleware.CORS)
    r.Use(middleware.Logger)

    // 公开路由
    r.HandleFunc("/api/login", userHandler.Login).Methods("POST")
    r.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok"}`))
    }).Methods("GET")

    // JSON-RPC 端点
    rpcRouter := NewRPCRouter(
        userHandler,
        dailyHandler,
        weeklyHandler,
        clockHandler,
        projectClockHandler,
        resourceHandler,
    )
    r.Handle("/api/rpc", rpcRouter).Methods("POST")

    // 需要认证的路由
    api := r.PathPrefix("/api").Subrouter()
    api.Use(middleware.Auth())

    // 用户信息
    api.HandleFunc("/user/me", userHandler.GetCurrentUser).Methods("GET")

    // 用户管理
    api.HandleFunc("/users", userHandler.ListUsers).Methods("GET")
    api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")

    // 日报管理
    api.HandleFunc("/daily-logs", dailyHandler.CreateDailyLog).Methods("POST")
    api.HandleFunc("/daily-logs", dailyHandler.ListDailyLogs).Methods("GET")
    api.HandleFunc("/daily-logs", dailyHandler.UpdateDailyLog).Methods("PUT")
    api.HandleFunc("/daily-logs", dailyHandler.DeleteDailyLog).Methods("DELETE")

    // 周报管理
    api.HandleFunc("/weekly-reports", weeklyHandler.CreateWeeklyReport).Methods("POST")
    api.HandleFunc("/weekly-reports", weeklyHandler.ListWeeklyReports).Methods("GET")
    api.HandleFunc("/weekly-reports", weeklyHandler.UpdateWeeklyReport).Methods("PUT")
    api.HandleFunc("/weekly-reports", weeklyHandler.DeleteWeeklyReport).Methods("DELETE")

    // 普通打卡管理
    api.HandleFunc("/clock-records", clockHandler.CreateClock).Methods("POST")
    api.HandleFunc("/clock-records", clockHandler.ListClocks).Methods("GET")
    api.HandleFunc("/clock-records", clockHandler.UpdateClock).Methods("PUT")
    api.HandleFunc("/clock-records", clockHandler.DeleteClock).Methods("DELETE")

    // 项目打卡管理
    api.HandleFunc("/project-clocks", projectClockHandler.CreateProjectClock).Methods("POST")
    api.HandleFunc("/project-clocks", projectClockHandler.ListProjectClocks).Methods("GET")
    api.HandleFunc("/project-clocks", projectClockHandler.UpdateProjectClock).Methods("PUT")
    api.HandleFunc("/project-clocks", projectClockHandler.DeleteProjectClock).Methods("DELETE")
    api.HandleFunc("/projects", projectClockHandler.GetProjects).Methods("GET")

    // 资源管理
    api.HandleFunc("/resources", resourceHandler.ListResources).Methods("GET")
    api.HandleFunc("/resources", resourceHandler.CreateResource).Methods("POST")
    api.HandleFunc("/resources", resourceHandler.UpdateResource).Methods("PUT")
    api.HandleFunc("/resources", resourceHandler.DeleteResource).Methods("DELETE")

    // 资源预约
    api.HandleFunc("/resource-bookings", resourceHandler.CreateBooking).Methods("POST")
    api.HandleFunc("/resource-bookings", resourceHandler.ListBookings).Methods("GET")
    api.HandleFunc("/resource-bookings", resourceHandler.CancelBooking).Methods("PUT")

    // 资源日志
    api.HandleFunc("/resource-logs", resourceHandler.ListResourceLogs).Methods("GET")

    return r
}