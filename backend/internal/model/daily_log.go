package model

import "time"

type DailyLog struct {
    ID           int       `json:"id" db:"id"`
    UserID       int       `json:"user_id" db:"user_id"`
    LogDate      string    `json:"log_date" db:"log_date"`
    WorkContent  string    `json:"work_content" db:"work_content"`
    PlanTomorrow string    `json:"plan_tomorrow" db:"plan_tomorrow"`
    Issues       string    `json:"issues" db:"issues"`
    CreatedBy    int       `json:"created_by" db:"created_by"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}