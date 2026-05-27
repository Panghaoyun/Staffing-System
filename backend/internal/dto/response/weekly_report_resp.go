package response

import "time"

type WeeklyReportResp struct {
    ID            int       `json:"id"`
    UserID        int       `json:"user_id"`
    UserName      string    `json:"user_name"`
    YearWeek      string    `json:"year_week"`
    WeekStartDate string    `json:"week_start_date"`
    WeekEndDate   string    `json:"week_end_date"`
    Summary       string    `json:"summary"`
    NextWeekPlan  string    `json:"next_week_plan"`
    Issues        string    `json:"issues"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}

type ListWeeklyReportResp struct {
    List  []WeeklyReportResp `json:"list"`
    Total int                `json:"total"`
    Page  int                `json:"page"`
    Size  int                `json:"size"`
}