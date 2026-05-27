package request

type CreateWeeklyReportReq struct {
    UserID         int    `json:"user_id"`
    YearWeek       string `json:"year_week"`
    WeekStartDate  string `json:"week_start_date"`
    WeekEndDate    string `json:"week_end_date"`
    Summary        string `json:"summary"`
    NextWeekPlan   string `json:"next_week_plan"`
    Issues         string `json:"issues"`
}

type UpdateWeeklyReportReq struct {
    Summary      string `json:"summary"`
    NextWeekPlan string `json:"next_week_plan"`
    Issues       string `json:"issues"`
}

type ListWeeklyReportReq struct {
    UserID    int    `form:"user_id"`
    StartDate string `form:"start_date"`
    EndDate   string `form:"end_date"`
    Page      int    `form:"page"`
    PageSize  int    `form:"page_size"`
}