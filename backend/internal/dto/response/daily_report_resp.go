package response

import "time"

type DailyLogResp struct {
    ID           int       `json:"id"`
    UserID       int       `json:"user_id"`
    UserName     string    `json:"user_name"`
    LogDate      string    `json:"log_date"`
    WorkContent  string    `json:"work_content"`
    PlanTomorrow string    `json:"plan_tomorrow"`
    Issues       string    `json:"issues"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type ListDailyLogResp struct {
    List  []DailyLogResp `json:"list"`
    Total int            `json:"total"`
    Page  int            `json:"page"`
    Size  int            `json:"size"`
}