package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"staffing-system/internal/middleware"
	"staffing-system/internal/model"
	"staffing-system/internal/service"
)

type WeeklyReportHandler struct {
	weeklyService *service.WeeklyReportService
}

func NewWeeklyReportHandler() *WeeklyReportHandler {
	return &WeeklyReportHandler{
		weeklyService: service.NewWeeklyReportService(),
	}
}

func (h *WeeklyReportHandler) CreateWeeklyReport(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var report model.WeeklyReport
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
		return
	}

	if claims.Role == "employee" && report.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能写自己的周报"})
		return
	}

	report.CreatedBy = claims.UserID
	if err := h.weeklyService.CreateWeeklyReport(&report); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, report)
}

func (h *WeeklyReportHandler) ListWeeklyReports(w http.ResponseWriter, r *http.Request) {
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

	reports, total, err := h.weeklyService.ListWeeklyReports(userID, startDate, endDate, page, pageSize)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"list":  reports,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *WeeklyReportHandler) UpdateWeeklyReport(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var req struct {
		ID           int    `json:"id"`
		Summary      string `json:"summary"`
		NextWeekPlan string `json:"next_week_plan"`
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

	existing, err := h.weeklyService.GetWeeklyReportByID(req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "周报不存在"})
		return
	}

	if claims.Role == "employee" && existing.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能修改自己的周报"})
		return
	}

	report := &model.WeeklyReport{
		ID:           req.ID,
		Summary:      req.Summary,
		NextWeekPlan: req.NextWeekPlan,
		Issues:       req.Issues,
	}

	if err := h.weeklyService.UpdateWeeklyReport(report); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "更新成功"})
}

func (h *WeeklyReportHandler) DeleteWeeklyReport(w http.ResponseWriter, r *http.Request) {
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
		existing, err := h.weeklyService.GetWeeklyReportByID(req.ID)
		if err != nil || existing == nil || existing.UserID != claims.UserID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能删除自己的周报"})
			return
		}
	}

	if err := h.weeklyService.DeleteWeeklyReport(req.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}
