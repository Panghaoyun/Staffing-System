package model

import "time"

type ClockRecord struct {
    ID            int       `json:"id" db:"id"`
    UserID        int       `json:"user_id" db:"user_id"`
    UserName      string    `json:"user_name" db:"user_name"`
    Team          string    `json:"team" db:"team"`
    ClockDate     string    `json:"clock_date" db:"clock_date"`
    WorkType      string    `json:"work_type" db:"work_type"`
    ClockInTime   *string   `json:"clock_in_time" db:"clock_in_time"`
    ClockOutTime  *string   `json:"clock_out_time" db:"clock_out_time"`
    WorkHours     float64   `json:"work_hours" db:"work_hours"`
    Status        string    `json:"status" db:"status"`
    Remark        string    `json:"remark" db:"remark"`
    ManualEntryBy int       `json:"manual_entry_by" db:"manual_entry_by"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
    UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// ClockRecordQuery 必须定义在这个文件中
type ClockRecordQuery struct {
    UserID    *int   `json:"user_id"`
    Team      string `json:"team"`
    StartDate string `json:"start_date"`
    EndDate   string `json:"end_date"`
    Status    string `json:"status"`
    Page      int    `json:"page"`
    PageSize  int    `json:"page_size"`
}