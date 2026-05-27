package repository

import (
    "database/sql"
    "staffing-system/internal/model"
    "staffing-system/pkg/db"
)

type DailyReportRepository struct{}

func NewDailyReportRepository() *DailyReportRepository {
    return &DailyReportRepository{}
}

func (r *DailyReportRepository) Create(daily *model.DailyLog) error {
    query := `INSERT INTO daily_logs (user_id, log_date, work_content, plan_tomorrow, issues, created_by) 
              VALUES (?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, daily.UserID, daily.LogDate, daily.WorkContent, 
        daily.PlanTomorrow, daily.Issues, daily.CreatedBy)
    return err
}

func (r *DailyReportRepository) GetByID(id int) (*model.DailyLog, error) {
    query := `SELECT id, user_id, log_date, work_content, plan_tomorrow, issues, created_by, created_at, updated_at 
              FROM daily_logs WHERE id = ?`
    daily := &model.DailyLog{}
    err := db.DB.QueryRow(query, id).Scan(&daily.ID, &daily.UserID, &daily.LogDate, &daily.WorkContent,
        &daily.PlanTomorrow, &daily.Issues, &daily.CreatedBy, &daily.CreatedAt, &daily.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return daily, err
}

func (r *DailyReportRepository) GetByUserAndDate(userID int, logDate string) (*model.DailyLog, error) {
    query := `SELECT id, user_id, log_date, work_content, plan_tomorrow, issues, created_by, created_at, updated_at 
              FROM daily_logs WHERE user_id = ? AND log_date = ?`
    daily := &model.DailyLog{}
    err := db.DB.QueryRow(query, userID, logDate).Scan(&daily.ID, &daily.UserID, &daily.LogDate, &daily.WorkContent,
        &daily.PlanTomorrow, &daily.Issues, &daily.CreatedBy, &daily.CreatedAt, &daily.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return daily, err
}

func (r *DailyReportRepository) List(userID *int, startDate, endDate string, page, pageSize int) ([]*model.DailyLog, int, error) {
    offset := (page - 1) * pageSize
    conditions := []string{"1=1"}
    args := []interface{}{}
    
    if userID != nil {
        conditions = append(conditions, "user_id = ?")
        args = append(args, *userID)
    }
    if startDate != "" {
        conditions = append(conditions, "log_date >= ?")
        args = append(args, startDate)
    }
    if endDate != "" {
        conditions = append(conditions, "log_date <= ?")
        args = append(args, endDate)
    }
    
    whereClause := ""
    for i, cond := range conditions {
        if i > 0 {
            whereClause += " AND "
        }
        whereClause += cond
    }
    
    countQuery := "SELECT COUNT(*) FROM daily_logs WHERE " + whereClause
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    query := `SELECT id, user_id, log_date, work_content, plan_tomorrow, issues, created_by, created_at, updated_at 
              FROM daily_logs WHERE ` + whereClause + ` ORDER BY log_date DESC LIMIT ? OFFSET ?`
    args = append(args, pageSize, offset)
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    logs := []*model.DailyLog{}
    for rows.Next() {
        log := &model.DailyLog{}
        err := rows.Scan(&log.ID, &log.UserID, &log.LogDate, &log.WorkContent, 
            &log.PlanTomorrow, &log.Issues, &log.CreatedBy, &log.CreatedAt, &log.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        logs = append(logs, log)
    }
    return logs, total, nil
}

func (r *DailyReportRepository) Update(daily *model.DailyLog) error {
    query := `UPDATE daily_logs SET work_content = ?, plan_tomorrow = ?, issues = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
    _, err := db.DB.Exec(query, daily.WorkContent, daily.PlanTomorrow, daily.Issues, daily.ID)
    return err
}

func (r *DailyReportRepository) Delete(id int) error {
    query := `DELETE FROM daily_logs WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}