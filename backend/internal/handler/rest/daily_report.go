package rest

import (
    "encoding/json"
    "net/http"
    "strconv"

    "staffing-system/internal/middleware"
    "staffing-system/internal/model"
    "staffing-system/internal/service"
)

type DailyReportHandler struct {
    dailyService *service.DailyReportService
}

func NewDailyReportHandler() *DailyReportHandler {
    return &DailyReportHandler{
        dailyService: service.NewDailyReportService(),
    }
}

func (h *DailyReportHandler) CreateDailyLog(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims == nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
        return
    }

    var log model.DailyLog
    if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }

    if claims.Role == "employee" && log.UserID != claims.UserID {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能写自己的日报"})
        return
    }

    log.CreatedBy = claims.UserID
    if err := h.dailyService.CreateDailyLog(&log); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }

    writeJSON(w, http.StatusCreated, log)
}

func (h *DailyReportHandler) ListDailyLogs(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims == nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
        return
    }

    var userID *int
    if claims.Role == "employee" {
        uid := claims.UserID
        userID = &uid
    } else if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
        uid, _ := strconv.Atoi(userIDStr)
        userID = &uid
    }

    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")
    page := getIntParam(r, "page", 1)
    pageSize := getIntParam(r, "page_size", 20)

    logs, total, err := h.dailyService.ListDailyLogs(userID, startDate, endDate, page, pageSize)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }

    writeJSON(w, http.StatusOK, map[string]interface{}{
        "list":  logs,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *DailyReportHandler) UpdateDailyLog(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims == nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
        return
    }

    var req struct {
        ID           int    `json:"id"`
        WorkContent  string `json:"work_content"`
        PlanTomorrow string `json:"plan_tomorrow"`
        Issues       string `json:"issues"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }

    if req.ID == 0 {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
        return
    }

    existing, err := h.dailyService.GetDailyLogByID(req.ID)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    if existing == nil {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "日报不存在"})
        return
    }

    if claims.Role == "employee" && existing.UserID != claims.UserID {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能修改自己的日报"})
        return
    }

    log := &model.DailyLog{
        ID:           req.ID,
        WorkContent:  req.WorkContent,
        PlanTomorrow: req.PlanTomorrow,
        Issues:       req.Issues,
    }

    if err := h.dailyService.UpdateDailyLog(log); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }

    writeJSON(w, http.StatusOK, map[string]string{"message": "更新成功"})
}

func (h *DailyReportHandler) DeleteDailyLog(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims == nil {
        writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
        return
    }

    var req struct {
        ID int `json:"id"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }

    if req.ID == 0 {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
        return
    }

    if claims.Role == "employee" {
        existing, err := h.dailyService.GetDailyLogByID(req.ID)
        if err != nil || existing == nil || existing.UserID != claims.UserID {
            writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能删除自己的日报"})
            return
        }
    }

    if err := h.dailyService.DeleteDailyLog(req.ID); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }

    writeJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}