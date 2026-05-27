package rest

import (
    "encoding/json"
    "net/http"
    "strconv"

    "staffing-system/internal/middleware"
    "staffing-system/internal/model"
    "staffing-system/internal/service"
)

type UserHandler struct {
    userService *service.UserService
}

func NewUserHandler() *UserHandler {
    return &UserHandler{
        userService: service.NewUserService(),
    }
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req model.LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }
    
    resp, err := h.userService.Login(req.Username, req.Password)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims == nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
        return
    }
    
    user, err := h.userService.GetUserByID(claims.UserID)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" && claims.Role != "hrbp" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "权限不足"})
        return
    }
    
    role := r.URL.Query().Get("role")
    team := r.URL.Query().Get("team")
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
    
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 20
    }
    
    users, total, err := h.userService.ListUsers(role, team, page, pageSize)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, map[string]interface{}{
        "list":  users,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "权限不足"})
        return
    }
    
    var user model.User
    if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }
    
    if err := h.userService.CreateUser(&user); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusCreated, user)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}