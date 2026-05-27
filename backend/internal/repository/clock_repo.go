package repository

import (
    "database/sql"
    "fmt"
    "strings"

    "staffing-system/internal/model"
    "staffing-system/pkg/db"
)

type ClockRepository struct{}

func NewClockRepository() *ClockRepository {
    return &ClockRepository{}
}

func (r *ClockRepository) Create(record *model.ClockRecord) error {
    query := `INSERT INTO clock_records 
              (user_id, user_name, team, clock_date, work_type, clock_in_time, clock_out_time, work_hours, status, remark, manual_entry_by) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, record.UserID, record.UserName, record.Team, record.ClockDate,
        record.WorkType, record.ClockInTime, record.ClockOutTime, record.WorkHours, record.Status, record.Remark, record.ManualEntryBy)
    return err
}

func (r *ClockRepository) GetByID(id int) (*model.ClockRecord, error) {
    query := `SELECT id, user_id, user_name, team, clock_date, work_type, clock_in_time, clock_out_time, 
              work_hours, status, remark, manual_entry_by, created_at, updated_at 
              FROM clock_records WHERE id = ?`
    record := &model.ClockRecord{}
    err := db.DB.QueryRow(query, id).Scan(&record.ID, &record.UserID, &record.UserName, &record.Team,
        &record.ClockDate, &record.WorkType, &record.ClockInTime, &record.ClockOutTime, &record.WorkHours,
        &record.Status, &record.Remark, &record.ManualEntryBy, &record.CreatedAt, &record.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return record, err
}

func (r *ClockRepository) List(userID *int, team, startDate, endDate, status string, page, pageSize int) ([]*model.ClockRecord, int, error) {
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
    if status != "" {
        conditions = append(conditions, "status = ?")
        args = append(args, status)
    }

    whereClause := strings.Join(conditions, " AND ")

    var total int
    countQuery := fmt.Sprintf("SELECT COUNT(*) FROM clock_records WHERE %s", whereClause)
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * pageSize
    if pageSize == 0 {
        pageSize = 20
    }

    dataQuery := fmt.Sprintf(`SELECT id, user_id, user_name, team, clock_date, work_type, clock_in_time, clock_out_time, 
                              work_hours, status, remark, manual_entry_by, created_at, updated_at 
                              FROM clock_records WHERE %s ORDER BY clock_date DESC LIMIT ? OFFSET ?`, whereClause)
    args = append(args, pageSize, offset)

    rows, err := db.DB.Query(dataQuery, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    records := []*model.ClockRecord{}
    for rows.Next() {
        record := &model.ClockRecord{}
        err := rows.Scan(&record.ID, &record.UserID, &record.UserName, &record.Team, &record.ClockDate,
            &record.WorkType, &record.ClockInTime, &record.ClockOutTime, &record.WorkHours,
            &record.Status, &record.Remark, &record.ManualEntryBy, &record.CreatedAt, &record.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        records = append(records, record)
    }
    return records, total, nil
}

func (r *ClockRepository) Update(record *model.ClockRecord) error {
    query := `UPDATE clock_records SET 
              clock_in_time = ?, 
              clock_out_time = ?, 
              work_hours = ?, 
              status = ?, 
              remark = ?, 
              updated_at = CURRENT_TIMESTAMP 
              WHERE id = ?`
    _, err := db.DB.Exec(query, 
        record.ClockInTime, 
        record.ClockOutTime, 
        record.WorkHours, 
        record.Status, 
        record.Remark, 
        record.ID)
    return err
}

func (r *ClockRepository) Delete(id int) error {
    query := `DELETE FROM clock_records WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}