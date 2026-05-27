package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"staffing-system/internal/middleware"
	"staffing-system/internal/model"
	"staffing-system/internal/service"
)

type ProjectClockHandler struct {
	projectClockService *service.ProjectClockService
}

func NewProjectClockHandler() *ProjectClockHandler {
	return &ProjectClockHandler{
		projectClockService: service.NewProjectClockService(),
	}
}

// 计算跨天工时（支持跨天：如23:00到02:00）
func calculateWorkHours(startTime, endTime string) float64 {
	start, _ := time.Parse("15:04:05", startTime)
	end, _ := time.Parse("15:04:05", endTime)
	// 如果结束时间小于开始时间，说明跨天了
	if end.Before(start) {
		end = end.Add(24 * time.Hour)
	}
	return end.Sub(start).Hours()
}

func (h *ProjectClockHandler) CreateProjectClock(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var record struct {
		UserID      int     `json:"user_id"`
		UserName    string  `json:"user_name"`
		Team        string  `json:"team"`
		ProjectID   int     `json:"project_id"`
		ProjectName string  `json:"project_name"`
		ClockDate   string  `json:"clock_date"`
		WorkType    string  `json:"work_type"`
		StartTime   string  `json:"start_time"`
		EndTime     string  `json:"end_time"`
		WorkHours   float64 `json:"work_hours"`
		WorkContent string  `json:"work_content"`
		Status      string  `json:"status"`
		Remark      string  `json:"remark"`
	}

	if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
		return
	}

	// 普通员工只能为自己打卡
	if claims.Role == "employee" && record.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能为自己打卡"})
		return
	}

	// 计算跨天工时
	workHours := record.WorkHours
	if workHours == 0 && record.StartTime != "" && record.EndTime != "" {
		workHours = calculateWorkHours(record.StartTime, record.EndTime)
		workHours = float64(int(workHours*100)) / 100 // 保留两位小数
	}

	projectRecord := &model.ProjectClockRecord{
		UserID:        record.UserID,
		UserName:      record.UserName,
		Team:          record.Team,
		ProjectID:     record.ProjectID,
		ProjectName:   record.ProjectName,
		ClockDate:     record.ClockDate,
		WorkType:      record.WorkType,
		StartTime:     &record.StartTime,
		EndTime:       &record.EndTime,
		WorkHours:     workHours,
		WorkContent:   record.WorkContent,
		Status:        record.Status,
		Remark:        record.Remark,
		ManualEntryBy: claims.UserID,
	}
	if projectRecord.Status == "" {
		projectRecord.Status = "正常"
	}
	if projectRecord.WorkType == "" {
		projectRecord.WorkType = "开发"
	}

	if err := h.projectClockService.CreateProjectClock(projectRecord); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, projectRecord)
}

func (h *ProjectClockHandler) ListProjectClocks(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var userID *int
	// 普通员工只能看自己的OBG打卡记录
	if claims.Role == "employee" {
		uid := claims.UserID
		userID = &uid
	} else if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		uid, _ := getIntParamFromQuery(r, "user_id", 0)
		userID = &uid
	}

	team := r.URL.Query().Get("team")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	page := getIntParam(r, "page", 1)
	pageSize := getIntParam(r, "page_size", 20)

	records, total, err := h.projectClockService.ListProjectClocks(userID, team, startDate, endDate, page, pageSize)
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

func (h *ProjectClockHandler) UpdateProjectClock(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var req struct {
		ID          int     `json:"id"`
		StartTime   *string `json:"start_time"`
		EndTime     *string `json:"end_time"`
		WorkHours   float64 `json:"work_hours"`
		WorkContent string  `json:"work_content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
		return
	}

	if req.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
		return
	}

	// 获取原记录，检查权限
	existing, err := h.projectClockService.GetProjectClockByID(req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "记录不存在"})
		return
	}

	// 普通员工只能修改自己的OBG打卡记录
	if claims.Role == "employee" && existing.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能修改自己的打卡记录"})
		return
	}

	// 重新计算工时
	workHours := req.WorkHours
	if workHours == 0 && req.StartTime != nil && req.EndTime != nil && *req.StartTime != "" && *req.EndTime != "" {
		workHours = calculateWorkHours(*req.StartTime, *req.EndTime)
		workHours = float64(int(workHours*100)) / 100
	}

	updateRecord := &model.ProjectClockRecord{
		ID:          req.ID,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		WorkHours:   workHours,
		WorkContent: req.WorkContent,
	}

	if err := h.projectClockService.UpdateProjectClock(updateRecord); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "更新成功"})
}

func (h *ProjectClockHandler) DeleteProjectClock(w http.ResponseWriter, r *http.Request) {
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

	// 获取原记录，检查权限
	existing, err := h.projectClockService.GetProjectClockByID(req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "记录不存在"})
		return
	}

	// 普通员工只能删除自己的OBG打卡记录
	if claims.Role == "employee" && existing.UserID != claims.UserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "只能删除自己的打卡记录"})
		return
	}

	if err := h.projectClockService.DeleteProjectClock(req.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}

func (h *ProjectClockHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectClockService.GetProjects()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

// 辅助函数：从 query 参数获取 int
func getIntParamFromQuery(r *http.Request, key string, defaultValue int) (int, error) {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultValue, nil
	}
	var result int
	_, err := fmt.Sscanf(val, "%d", &result)
	if err != nil {
		return defaultValue, err
	}
	return result, nil
}
