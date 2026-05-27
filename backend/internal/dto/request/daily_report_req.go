package request

type CreateDailyLogReq struct {
    UserID       int    `json:"user_id"`
    LogDate      string `json:"log_date"`
    WorkContent  string `json:"work_content"`
    PlanTomorrow string `json:"plan_tomorrow"`
    Issues       string `json:"issues"`
}

type UpdateDailyLogReq struct {
    WorkContent  string `json:"work_content"`
    PlanTomorrow string `json:"plan_tomorrow"`
    Issues       string `json:"issues"`
}

type ListDailyLogReq struct {
    UserID    int    `form:"user_id"`
    StartDate string `form:"start_date"`
    EndDate   string `form:"end_date"`
    Page      int    `form:"page"`
    PageSize  int    `form:"page_size"`
}