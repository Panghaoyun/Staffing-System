package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"staffing-system/internal/middleware"
	"staffing-system/internal/model"
	"staffing-system/internal/service"
)

type ClockHandler struct {
	clockService *service.ClockService
}

func NewClockHandler() *ClockHandler {
	return &ClockHandler{
		clockService: service.NewClockService(),
	}
}

func (h *ClockHandler) CreateClock(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var record model.ClockRecord
	if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
		return
	}

	// 普通员工只能为自己打卡
	if claims.Role == "employee" && record.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能为自己打卡"})
		return
	}

	record.ManualEntryBy = claims.UserID
	if err := h.clockService.CreateClock(&record); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, record)
}

func (h *ClockHandler) ListClocks(w http.ResponseWriter, r *http.Request) {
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

	team := r.URL.Query().Get("team")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	status := r.URL.Query().Get("status")
	page := getIntParam(r, "page", 1)
	pageSize := getIntParam(r, "page_size", 20)

	records, total, err := h.clockService.ListClocks(userID, team, startDate, endDate, status, page, pageSize)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"list":  records,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *ClockHandler) UpdateClock(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var req struct {
		ID           int     `json:"id"`
		ClockInTime  *string `json:"clock_in_time"`
		ClockOutTime *string `json:"clock_out_time"`
		WorkHours    float64 `json:"work_hours"`
		Status       string  `json:"status"`
		Remark       string  `json:"remark"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
		return
	}

	if req.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
		return
	}

	// 先获取原有记录
	existing, err := h.clockService.GetClockByID(req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "记录不存在"})
		return
	}

	// 只更新传入的字段，保留原有值
	if req.ClockInTime != nil {
		existing.ClockInTime = req.ClockInTime
	}
	if req.ClockOutTime != nil {
		existing.ClockOutTime = req.ClockOutTime
	}
	if req.WorkHours > 0 {
		existing.WorkHours = req.WorkHours
	}
	if req.Status != "" {
		existing.Status = req.Status
	}
	if req.Remark != "" {
		existing.Remark = req.Remark
	}

	if err := h.clockService.UpdateClock(existing); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "更新成功"})
}

func (h *ClockHandler) DeleteClock(w http.ResponseWriter, r *http.Request) {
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

	if err := h.clockService.DeleteClock(req.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}
