package repository

import (
    "database/sql"
    "staffing-system/internal/model"
    "staffing-system/pkg/db"
)

type WeeklyReportRepository struct{}

func NewWeeklyReportRepository() *WeeklyReportRepository {
    return &WeeklyReportRepository{}
}

func (r *WeeklyReportRepository) Create(weekly *model.WeeklyReport) error {
    query := `INSERT INTO weekly_reports 
              (user_id, year_week, week_start_date, week_end_date, summary, next_week_plan, issues, created_by) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, weekly.UserID, weekly.YearWeek, weekly.WeekStartDate, 
        weekly.WeekEndDate, weekly.Summary, weekly.NextWeekPlan, weekly.Issues, weekly.CreatedBy)
    return err
}

func (r *WeeklyReportRepository) GetByID(id int) (*model.WeeklyReport, error) {
    query := `SELECT id, user_id, year_week, week_start_date, week_end_date, summary, next_week_plan, issues, created_by, created_at, updated_at 
              FROM weekly_reports WHERE id = ?`
    weekly := &model.WeeklyReport{}
    err := db.DB.QueryRow(query, id).Scan(&weekly.ID, &weekly.UserID, &weekly.YearWeek, 
        &weekly.WeekStartDate, &weekly.WeekEndDate, &weekly.Summary, &weekly.NextWeekPlan, 
        &weekly.Issues, &weekly.CreatedBy, &weekly.CreatedAt, &weekly.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return weekly, err
}

func (r *WeeklyReportRepository) GetByUserAndWeek(userID int, yearWeek string) (*model.WeeklyReport, error) {
    query := `SELECT id, user_id, year_week, week_start_date, week_end_date, summary, next_week_plan, issues, created_by, created_at, updated_at 
              FROM weekly_reports WHERE user_id = ? AND year_week = ?`
    weekly := &model.WeeklyReport{}
    err := db.DB.QueryRow(query, userID, yearWeek).Scan(&weekly.ID, &weekly.UserID, &weekly.YearWeek,
        &weekly.WeekStartDate, &weekly.WeekEndDate, &weekly.Summary, &weekly.NextWeekPlan,
        &weekly.Issues, &weekly.CreatedBy, &weekly.CreatedAt, &weekly.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return weekly, err
}

func (r *WeeklyReportRepository) List(userID *int, startDate, endDate string, page, pageSize int) ([]*model.WeeklyReport, int, error) {
    offset := (page - 1) * pageSize
    conditions := []string{"1=1"}
    args := []interface{}{}
    
    if userID != nil {
        conditions = append(conditions, "user_id = ?")
        args = append(args, *userID)
    }
    if startDate != "" {
        conditions = append(conditions, "week_start_date >= ?")
        args = append(args, startDate)
    }
    if endDate != "" {
        conditions = append(conditions, "week_end_date <= ?")
        args = append(args, endDate)
    }
    
    whereClause := ""
    for i, cond := range conditions {
        if i > 0 {
            whereClause += " AND "
        }
        whereClause += cond
    }
    
    countQuery := "SELECT COUNT(*) FROM weekly_reports WHERE " + whereClause
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    query := `SELECT id, user_id, year_week, week_start_date, week_end_date, summary, next_week_plan, issues, created_by, created_at, updated_at 
              FROM weekly_reports WHERE ` + whereClause + ` ORDER BY week_start_date DESC LIMIT ? OFFSET ?`
    args = append(args, pageSize, offset)
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    reports := []*model.WeeklyReport{}
    for rows.Next() {
        report := &model.WeeklyReport{}
        err := rows.Scan(&report.ID, &report.UserID, &report.YearWeek, &report.WeekStartDate,
            &report.WeekEndDate, &report.Summary, &report.NextWeekPlan, &report.Issues,
            &report.CreatedBy, &report.CreatedAt, &report.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        reports = append(reports, report)
    }
    return reports, total, nil
}

func (r *WeeklyReportRepository) Update(weekly *model.WeeklyReport) error {
    query := `UPDATE weekly_reports SET summary = ?, next_week_plan = ?, issues = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
    _, err := db.DB.Exec(query, weekly.Summary, weekly.NextWeekPlan, weekly.Issues, weekly.ID)
    return err
}

func (r *WeeklyReportRepository) Delete(id int) error {
    query := `DELETE FROM weekly_reports WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}