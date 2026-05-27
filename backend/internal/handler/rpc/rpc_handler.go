package rpc

import (
	"encoding/json"
	"net/http"

	"staffing-system/internal/middleware"
	"staffing-system/internal/service"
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

type RPCHandler struct {
	userService         *service.UserService
	dailyService        *service.DailyReportService
	weeklyService       *service.WeeklyReportService
	clockService        *service.ClockService
	projectClockService *service.ProjectClockService
	resourceService     *service.ResourceService
}

func NewRPCHandler() *RPCHandler {
	return &RPCHandler{
		userService:         service.NewUserService(),
		dailyService:        service.NewDailyReportService(),
		weeklyService:       service.NewWeeklyReportService(),
		clockService:        service.NewClockService(),
		projectClockService: service.NewProjectClockService(),
		resourceService:     service.NewResourceService(),
	}
}

func (h *RPCHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, 0, -32600, "Invalid Request")
		return
	}

	var rpcReq RPCRequest
	if err := json.NewDecoder(r.Body).Decode(&rpcReq); err != nil {
		h.sendError(w, 0, -32700, "Parse error")
		return
	}

	if rpcReq.JSONRPC != "2.0" {
		h.sendError(w, rpcReq.ID, -32600, "Invalid JSON-RPC version")
		return
	}

	// 不需要认证的方法
	switch rpcReq.Method {
	case "user.login":
		h.handleLogin(w, rpcReq)
		return
	}

	// 需要认证的方法 - 从 context 获取用户信息
	claimsVal := r.Context().Value(middleware.UserContextKey)
	if claimsVal == nil {
		h.sendError(w, rpcReq.ID, -32001, "Unauthorized")
		return
	}

	claims, ok := claimsVal.(*auth.Claims)
	if !ok || claims == nil {
		h.sendError(w, rpcReq.ID, -32001, "Unauthorized")
		return
	}

	switch rpcReq.Method {
	// 用户相关
	case "user.getCurrent":
		h.handleGetCurrentUser(w, rpcReq, claims)
	case "user.list":
		h.handleListUsers(w, rpcReq, claims)

	// 日报相关
	case "daily.create":
		h.handleCreateDaily(w, rpcReq, claims)
	case "daily.list":
		h.handleListDaily(w, rpcReq, claims)
	case "daily.update":
		h.handleUpdateDaily(w, rpcReq, claims)
	case "daily.delete":
		h.handleDeleteDaily(w, rpcReq, claims)

	// 周报相关
	case "weekly.create":
		h.handleCreateWeekly(w, rpcReq, claims)
	case "weekly.list":
		h.handleListWeekly(w, rpcReq, claims)
	case "weekly.update":
		h.handleUpdateWeekly(w, rpcReq, claims)
	case "weekly.delete":
		h.handleDeleteWeekly(w, rpcReq, claims)

	// 普通打卡相关
	case "clock.create":
		h.handleCreateClock(w, rpcReq, claims)
	case "clock.list":
		h.handleListClock(w, rpcReq, claims)
	case "clock.update":
		h.handleUpdateClock(w, rpcReq, claims)
	case "clock.delete":
		h.handleDeleteClock(w, rpcReq, claims)

	// 项目打卡相关
	case "projectClock.create":
		h.handleCreateProjectClock(w, rpcReq, claims)
	case "projectClock.list":
		h.handleListProjectClock(w, rpcReq, claims)
	case "projectClock.update":
		h.handleUpdateProjectClock(w, rpcReq, claims)
	case "projectClock.delete":
		h.handleDeleteProjectClock(w, rpcReq, claims)
	case "project.list":
		h.handleListProjects(w, rpcReq, claims)

	// 资源相关
	case "resource.list":
		h.handleListResources(w, rpcReq, claims)
	case "resource.booking.create":
		h.handleCreateBooking(w, rpcReq, claims)
	case "resource.booking.list":
		h.handleListBookings(w, rpcReq, claims)
	case "resource.booking.cancel":
		h.handleCancelBooking(w, rpcReq, claims)
	case "resource.log.list":
		h.handleListResourceLogs(w, rpcReq, claims)

	default:
		h.sendError(w, rpcReq.ID, -32601, "Method not found")
	}
}

func (h *RPCHandler) sendResult(w http.ResponseWriter, id int, result interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(RPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      id,
	})
}

func (h *RPCHandler) sendError(w http.ResponseWriter, id int, code int, message string) {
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

// ========== 登录（无需认证）==========
func (h *RPCHandler) handleLogin(w http.ResponseWriter, rpcReq RPCRequest) {
	var params struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(rpcReq.Params, &params); err != nil {
		h.sendError(w, rpcReq.ID, -32602, "Invalid params")
		return
	}

	result, err := h.userService.Login(params.Username, params.Password)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, result)
}

// ========== 用户相关 ==========
func (h *RPCHandler) handleGetCurrentUser(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	user, err := h.userService.GetUserByID(claims.UserID)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, user)
}

func (h *RPCHandler) handleListUsers(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	if claims.Role != "admin" && claims.Role != "hrbp" {
		h.sendError(w, rpcReq.ID, -32003, "Permission denied")
		return
	}

	var params struct {
		Role     string `json:"role"`
		Team     string `json:"team"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	json.Unmarshal(rpcReq.Params, &params)

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 20
	}

	users, total, err := h.userService.ListUsers(params.Role, params.Team, params.Page, params.PageSize)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  users,
		"total": total,
		"page":  params.Page,
		"size":  params.PageSize,
	})
}

// ========== 日报相关 ==========
func (h *RPCHandler) handleCreateDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	var params struct {
		UserID       int    `json:"user_id"`
		LogDate      string `json:"log_date"`
		WorkContent  string `json:"work_content"`
		PlanTomorrow string `json:"plan_tomorrow"`
		Issues       string `json:"issues"`
	}
	if err := json.Unmarshal(rpcReq.Params, &params); err != nil {
		h.sendError(w, rpcReq.ID, -32602, "Invalid params")
		return
	}

	if claims.Role == "employee" && params.UserID != claims.UserID {
		h.sendError(w, rpcReq.ID, -32003, "只能写自己的日报")
		return
	}

	h.sendResult(w, rpcReq.ID, map[string]string{"message": "创建成功"})
}

func (h *RPCHandler) handleListDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	var params struct {
		UserID    int    `json:"user_id"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
		Page      int    `json:"page"`
		PageSize  int    `json:"page_size"`
	}
	json.Unmarshal(rpcReq.Params, &params)

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 20
	}

	var userID *int
	if claims.Role == "employee" {
		uid := claims.UserID
		userID = &uid
	} else if params.UserID != 0 {
		uid := params.UserID
		userID = &uid
	}

	logs, total, err := h.dailyService.ListDailyLogs(userID, params.StartDate, params.EndDate, params.Page, params.PageSize)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  logs,
		"total": total,
		"page":  params.Page,
		"size":  params.PageSize,
	})
}

func (h *RPCHandler) handleUpdateDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "更新成功"})
}

func (h *RPCHandler) handleDeleteDaily(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "删除成功"})
}

// ========== 周报相关 ==========
func (h *RPCHandler) handleCreateWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "创建成功"})
}

func (h *RPCHandler) handleListWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	var params struct {
		UserID    int    `json:"user_id"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
		Page      int    `json:"page"`
		PageSize  int    `json:"page_size"`
	}
	json.Unmarshal(rpcReq.Params, &params)

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 20
	}

	var userID *int
	if claims.Role == "employee" {
		uid := claims.UserID
		userID = &uid
	} else if params.UserID != 0 {
		uid := params.UserID
		userID = &uid
	}

	reports, total, err := h.weeklyService.ListWeeklyReports(userID, params.StartDate, params.EndDate, params.Page, params.PageSize)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  reports,
		"total": total,
		"page":  params.Page,
		"size":  params.PageSize,
	})
}

func (h *RPCHandler) handleUpdateWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "更新成功"})
}

func (h *RPCHandler) handleDeleteWeekly(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "删除成功"})
}

// ========== 普通打卡相关 ==========
func (h *RPCHandler) handleCreateClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	if claims.Role != "admin" && claims.Role != "hrbp" {
		h.sendError(w, rpcReq.ID, -32003, "只有HRBP和管理员可以录入打卡")
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "创建成功"})
}

func (h *RPCHandler) handleListClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  []interface{}{},
		"total": 0,
		"page":  1,
		"size":  20,
	})
}

func (h *RPCHandler) handleUpdateClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "更新成功"})
}

func (h *RPCHandler) handleDeleteClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "删除成功"})
}

// ========== 项目打卡相关 ==========
func (h *RPCHandler) handleCreateProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "创建成功"})
}

func (h *RPCHandler) handleListProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  []interface{}{},
		"total": 0,
		"page":  1,
		"size":  20,
	})
}

func (h *RPCHandler) handleUpdateProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "更新成功"})
}

func (h *RPCHandler) handleDeleteProjectClock(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "删除成功"})
}

func (h *RPCHandler) handleListProjects(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	projects, err := h.projectClockService.GetProjects()
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, projects)
}

// ========== 资源相关 ==========
func (h *RPCHandler) handleListResources(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	var params struct {
		ResourceType string `json:"resource_type"`
		Page         int    `json:"page"`
		PageSize     int    `json:"page_size"`
	}
	json.Unmarshal(rpcReq.Params, &params)

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 20
	}

	resources, total, err := h.resourceService.ListResources(params.ResourceType, params.Page, params.PageSize)
	if err != nil {
		h.sendError(w, rpcReq.ID, -32000, err.Error())
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  resources,
		"total": total,
		"page":  params.Page,
		"size":  params.PageSize,
	})
}

func (h *RPCHandler) handleCreateBooking(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "预约成功"})
}

func (h *RPCHandler) handleListBookings(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  []interface{}{},
		"total": 0,
		"page":  1,
		"size":  20,
	})
}

func (h *RPCHandler) handleCancelBooking(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	h.sendResult(w, rpcReq.ID, map[string]string{"message": "取消成功"})
}

func (h *RPCHandler) handleListResourceLogs(w http.ResponseWriter, rpcReq RPCRequest, claims *auth.Claims) {
	if claims.Role != "admin" && claims.Role != "hrbp" {
		h.sendError(w, rpcReq.ID, -32003, "Permission denied")
		return
	}
	h.sendResult(w, rpcReq.ID, map[string]interface{}{
		"list":  []interface{}{},
		"total": 0,
		"page":  1,
		"size":  20,
	})
}
