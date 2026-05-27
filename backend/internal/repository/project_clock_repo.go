package repository

import (
    "database/sql"
    "fmt"
    "strings"

    "staffing-system/internal/model"
    "staffing-system/pkg/db"
)

type ProjectClockRepository struct{}

func NewProjectClockRepository() *ProjectClockRepository {
    return &ProjectClockRepository{}
}

func (r *ProjectClockRepository) Create(record *model.ProjectClockRecord) error {
    query := `INSERT INTO project_clock_records 
              (user_id, user_name, team, project_id, project_name, clock_date, work_type, 
               start_time, end_time, work_hours, work_content, status, remark, manual_entry_by) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, record.UserID, record.UserName, record.Team, record.ProjectID,
        record.ProjectName, record.ClockDate, record.WorkType, record.StartTime, record.EndTime,
        record.WorkHours, record.WorkContent, record.Status, record.Remark, record.ManualEntryBy)
    return err
}

func (r *ProjectClockRepository) GetByID(id int) (*model.ProjectClockRecord, error) {
    query := `SELECT id, user_id, user_name, team, project_id, project_name, clock_date, work_type,
              start_time, end_time, work_hours, work_content, status, remark, manual_entry_by, created_at, updated_at 
              FROM project_clock_records WHERE id = ?`
    record := &model.ProjectClockRecord{}
    err := db.DB.QueryRow(query, id).Scan(&record.ID, &record.UserID, &record.UserName, &record.Team,
        &record.ProjectID, &record.ProjectName, &record.ClockDate, &record.WorkType,
        &record.StartTime, &record.EndTime, &record.WorkHours, &record.WorkContent,
        &record.Status, &record.Remark, &record.ManualEntryBy, &record.CreatedAt, &record.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return record, err
}

func (r *ProjectClockRepository) List(userID *int, team, startDate, endDate string, page, pageSize int) ([]*model.ProjectClockRecord, int, error) {
    conditions := []string{"1=1"}
    args := []interface{}{}

    if userID != nil {
        conditions = append(conditions, "user_id = ?")
        args = append(args, *userID)
    }
    if team != "" {
        conditions = append(conditions, "team = ?")
        args = append(args, team)
    }
    if startDate != "" {
        conditions = append(conditions, "clock_date >= ?")
        args = append(args, startDate)
    }
    if endDate != "" {
        conditions = append(conditions, "clock_date <= ?")
        args = append(args, endDate)
    }

    whereClause := strings.Join(conditions, " AND ")

    countQuery := fmt.Sprintf("SELECT COUNT(*) FROM project_clock_records WHERE %s", whereClause)
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * pageSize
    if pageSize == 0 {
        pageSize = 20
    }

    dataQuery := fmt.Sprintf(`SELECT id, user_id, user_name, team, project_id, project_name, clock_date, work_type,
                              start_time, end_time, work_hours, work_content, status, remark, manual_entry_by, created_at, updated_at 
                              FROM project_clock_records WHERE %s ORDER BY clock_date DESC LIMIT ? OFFSET ?`, whereClause)
    args = append(args, pageSize, offset)

    rows, err := db.DB.Query(dataQuery, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    records := []*model.ProjectClockRecord{}
    for rows.Next() {
        record := &model.ProjectClockRecord{}
        err := rows.Scan(&record.ID, &record.UserID, &record.UserName, &record.Team, &record.ProjectID,
            &record.ProjectName, &record.ClockDate, &record.WorkType, &record.StartTime, &record.EndTime,
            &record.WorkHours, &record.WorkContent, &record.Status, &record.Remark, &record.ManualEntryBy,
            &record.CreatedAt, &record.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        records = append(records, record)
    }
    return records, total, nil
}

func (r *ProjectClockRepository) Update(record *model.ProjectClockRecord) error {
    query := `UPDATE project_clock_records SET work_type = ?, start_time = ?, end_time = ?, 
              work_hours = ?, work_content = ?, status = ?, remark = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
    _, err := db.DB.Exec(query, record.WorkType, record.StartTime, record.EndTime,
        record.WorkHours, record.WorkContent, record.Status, record.Remark, record.ID)
    return err
}

func (r *ProjectClockRepository) Delete(id int) error {
    query := `DELETE FROM project_clock_records WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}

func (r *ProjectClockRepository) GetProjects() ([]*model.Project, error) {
    query := `SELECT id, project_name, project_code, description, status, start_date, end_date, created_at 
              FROM projects WHERE status = '进行中' ORDER BY project_name`
    rows, err := db.DB.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    projects := []*model.Project{}
    for rows.Next() {
        proj := &model.Project{}
        err := rows.Scan(&proj.ID, &proj.ProjectName, &proj.ProjectCode, &proj.Description,
            &proj.Status, &proj.StartDate, &proj.EndDate, &proj.CreatedAt)
        if err != nil {
            return nil, err
        }
        projects = append(projects, proj)
    }
    return projects, nil
}