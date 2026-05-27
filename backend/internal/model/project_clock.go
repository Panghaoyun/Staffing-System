package model

import "time"

type ProjectClockRecord struct {
    ID            int       `json:"id" db:"id"`
    UserID        int       `json:"user_id" db:"user_id"`
    UserName      string    `json:"user_name" db:"user_name"`
    Team          string    `json:"team" db:"team"`
    ProjectID     int       `json:"project_id" db:"project_id"`
    ProjectName   string    `json:"project_name" db:"project_name"`
    ClockDate     string    `json:"clock_date" db:"clock_date"`
    WorkType      string    `json:"work_type" db:"work_type"`
    StartTime     *string   `json:"start_time" db:"start_time"`
    EndTime       *string   `json:"end_time" db:"end_time"`
    WorkHours     float64   `json:"work_hours" db:"work_hours"`
    WorkContent   string    `json:"work_content" db:"work_content"`
    Status        string    `json:"status" db:"status"`
    Remark        string    `json:"remark" db:"remark"`
    ManualEntryBy int       `json:"manual_entry_by" db:"manual_entry_by"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
    UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type Project struct {
    ID          int       `json:"id" db:"id"`
    ProjectName string    `json:"project_name" db:"project_name"`
    ProjectCode string    `json:"project_code" db:"project_code"`
    Description string    `json:"description" db:"description"`
    Status      string    `json:"status" db:"status"`
    StartDate   *string   `json:"start_date" db:"start_date"`
    EndDate     *string   `json:"end_date" db:"end_date"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
}