package router

import (
    "encoding/json"
    "net/http"

    "staffing-system/internal/handler/rest"
    "staffing-system/internal/middleware"
    "staffing-system/pkg/auth"
)

type RPCRequest struct {
    JSONRPC string          `json:"jsonrpc"`
    Method  string          `json:"method"`
    Params  json.RawMessage `json:"params"`
    ID      int             `json:"id"`
}

type RPCResponse struct {
    JSONRPC string      `json:"jsonrpc"`
    Result  interface{} `json:"result,omitempty"`
    Error   *RPCError   `json:"error,omitempty"`
    ID      int         `json:"id"`
}

type RPCError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

type RPCRouter struct {
    userHandler         *rest.UserHandler
    dailyHandler        *rest.DailyReportHandler
    weeklyHandler       *rest.WeeklyReportHandler
    clockHandler        *rest.ClockHandler
    projectClockHandler *rest.ProjectClockHandler
    resourceHandler     *rest.ResourceHandler
}

func NewRPCRouter(
    userHandler *rest.UserHandler,
    dailyHandler *rest.DailyReportHandler,
    weeklyHandler *rest.WeeklyReportHandler,
    clockHandler *rest.ClockHandler,
    projectClockHandler *rest.ProjectClockHandler,
    resourceHandler *rest.ResourceHandler,
) *RPCRouter {
    return &RPCRouter{
        userHandler:         userHandler,
        dailyHandler:        dailyHandler,
        weeklyHandler:       weeklyHandler,
        clockHandler:        clockHandler,
        projectClockHandler: projectClockHandler,
        resourceHandler:     resourceHandler,
    }
}

func (rt *RPCRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        rt.sendError(w, 0, -32600, "Invalid Request")
        return
    }

    var rpcReq RPCRequest
    if err := json.NewDecoder(r.Body).Decode(&rpcReq); err != nil {
        rt.sendError(w, 0, -32700, "Parse error")
        return
    }

    if rpcReq.JSONRPC != "2.0" {
        rt.sendError(w, rpcReq.ID, -32600, "Invalid JSON-RPC version")
        return
    }

    // 不需要认证的方法
    switch rpcReq.Method {
    case "user.login":
        rt.handleLogin(w, r, rpcReq)
        return
    }

    // 需要认证的方法
    claimsVal := r.Context().Value(middleware.UserContextKey)
    if claimsVal == nil {
        rt.sendError(w, rpcReq.ID, -32001, "Unauthorized")
        return
    }

    claims, ok := claimsVal.(*auth.Claims)
    if !ok || claims == nil {
        rt.sendError(w, rpcReq.ID, -32001, "Unauthorized")
        return
    }

    switch rpcReq.Method {
    case "user.getCurrent":
        rt.handleGetCurrentUser(w, rpcReq, claims)
    case "user.list":
        rt.handleListUsers(w, rpcReq, claims)
    case "daily.create":
        rt.handleCreateDaily(w, rpcReq, claims)
    case "daily.list":
        rt.handleListDaily(w, rpcReq, claims)
    case "daily.update":
        rt.handleUpdateDaily(w, rpcReq, claims)
    case "daily.delete":
        rt.handleDeleteDaily(w, rpcReq, claims)
    case "weekly.create":
        rt.handleCreateWeekly(w, rpcReq, claims)
    case "weekly.list":
        rt.handleListWeekly(w, rpcReq, claims)
    case "weekly.update":
        rt.handleUpdateWeekly(w, rpcReq, claims)
    case "weekly.delete":
        rt.handleDeleteWeekly(w, rpcReq, claims)
    case "clock.create":
        rt.handleCreateClock(w, rpcReq, claims)
    case "clock.list":
        rt.handleListClock(w, rpcReq, claims)
    case "clock.update":
        rt.handleUpdateClock(w, rpcReq, claims)
    case "clock.delete":
        rt.handleDeleteClock(w, rpcReq, claims)
    case "projectClock.create":
        rt.handleCreateProjectClock(w, rpcReq, claims)
    case "projectClock.list":
        rt.handleListProjectClock(w, rpcReq, claims)
    case "projectClock.update":
        rt.handleUpdateProjectClock(w, rpcReq, claims)
    case "projectClock.delete":
        rt.handleDeleteProjectClock(w, rpcReq, claims)
    case "project.list":
        rt.handleListProjects(w, rpcReq, claims)
    case "resource.list":
        rt.handleListResources(w, rpcReq, claims)
    case "resource.booking.create":
        rt.handleCreateBooking(w, rpcReq, claims)
    case "resource.booking.list":
        rt.handleListBookings(w, rpcReq, claims)
    case "resource.booking.cancel":
        rt.handleCancelBooking(w, rpcReq, claims)
    case "resource.log.list":
        rt.handleListResourceLogs(w, rpcReq, claims)
    default:
        rt.sendError(w, rpcReq.ID, -32601, "Method not found")
    }
}

func (rt *RPCRouter) sendResult(w http.ResponseWriter, id int, result interface{}) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(RPCResponse{
        JSONRPC: "2.0",
        Result:  result,
        ID:      id,
    })
}

func (rt *RPCRouter) sendError(w http.ResponseWriter, id int, code int, message string) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(RPCResponse{
        JSONRPC: "2.0",
        Error: &RPCError{
            Code:    code,
            Message: message,
        },
        ID: id,
    })
}

func (rt *RPCRouter) handleLogin(w http.ResponseWriter, r *http.Request, rpcReq RPCRequest) {
    rt.userHandler.Login(w, r)
}

func (rt *RPCRouter) handleGetCurrentUser(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.userHandler.GetCurrentUser(w, nil)
}

func (rt *RPCRouter) handleListUsers(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.userHandler.ListUsers(w, nil)
}

func (rt *RPCRouter) handleCreateDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.dailyHandler.CreateDailyLog(w, nil)
}

func (rt *RPCRouter) handleListDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.dailyHandler.ListDailyLogs(w, nil)
}

func (rt *RPCRouter) handleUpdateDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.dailyHandler.UpdateDailyLog(w, nil)
}

func (rt *RPCRouter) handleDeleteDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.dailyHandler.DeleteDailyLog(w, nil)
}

func (rt *RPCRouter) handleCreateWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.weeklyHandler.CreateWeeklyReport(w, nil)
}

func (rt *RPCRouter) handleListWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.weeklyHandler.ListWeeklyReports(w, nil)
}

func (rt *RPCRouter) handleUpdateWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.weeklyHandler.UpdateWeeklyReport(w, nil)
}

func (rt *RPCRouter) handleDeleteWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.weeklyHandler.DeleteWeeklyReport(w, nil)
}

func (rt *RPCRouter) handleCreateClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.clockHandler.CreateClock(w, nil)
}

func (rt *RPCRouter) handleListClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.clockHandler.ListClocks(w, nil)
}

func (rt *RPCRouter) handleUpdateClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.clockHandler.UpdateClock(w, nil)
}

func (rt *RPCRouter) handleDeleteClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.clockHandler.DeleteClock(w, nil)
}

func (rt *RPCRouter) handleCreateProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.projectClockHandler.CreateProjectClock(w, nil)
}

func (rt *RPCRouter) handleListProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.projectClockHandler.ListProjectClocks(w, nil)
}

func (rt *RPCRouter) handleUpdateProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.projectClockHandler.UpdateProjectClock(w, nil)
}

func (rt *RPCRouter) handleDeleteProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.projectClockHandler.DeleteProjectClock(w, nil)
}

func (rt *RPCRouter) handleListProjects(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.projectClockHandler.GetProjects(w, nil)
}

func (rt *RPCRouter) handleListResources(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.resourceHandler.ListResources(w, nil)
}

func (rt *RPCRouter) handleCreateBooking(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.resourceHandler.CreateBooking(w, nil)
}

func (rt *RPCRouter) handleListBookings(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.resourceHandler.ListBookings(w, nil)
}

func (rt *RPCRouter) handleCancelBooking(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.resourceHandler.CancelBooking(w, nil)
}

func (rt *RPCRouter) handleListResourceLogs(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
    rt.resourceHandler.ListResourceLogs(w, nil)
}