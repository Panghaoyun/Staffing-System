package model

import "time"

type WeeklyReport struct {
    ID            int       `json:"id" db:"id"`
    UserID        int       `json:"user_id" db:"user_id"`
    YearWeek      string    `json:"year_week" db:"year_week"`
    WeekStartDate string    `json:"week_start_date" db:"week_start_date"`
    WeekEndDate   string    `json:"week_end_date" db:"week_end_date"`
    Summary       string    `json:"summary" db:"summary"`
    NextWeekPlan  string    `json:"next_week_plan" db:"next_week_plan"`
    Issues        string    `json:"issues" db:"issues"`
    CreatedBy     int       `json:"created_by" db:"created_by"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
    UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}