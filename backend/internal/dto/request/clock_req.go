package request

type CreateClockReq struct {
    UserID       int     `json:"user_id" binding:"required"`
    UserName     string  `json:"user_name" binding:"required"`
    Team         string  `json:"team"`
    ClockDate    string  `json:"clock_date" binding:"required"`
    WorkType     string  `json:"work_type"`
    ClockInTime  *string `json:"clock_in_time"`
    ClockOutTime *string `json:"clock_out_time"`
    WorkHours    float64 `json:"work_hours"`
    Status       string  `json:"status" binding:"required"`
    Remark       string  `json:"remark"`
}

type UpdateClockReq struct {
    WorkType     string  `json:"work_type"`
    ClockInTime  *string `json:"clock_in_time"`
    ClockOutTime *string `json:"clock_out_time"`
    WorkHours    float64 `json:"work_hours"`
    Status       string  `json:"status"`
    Remark       string  `json:"remark"`
}

type ListClockReq struct {
    UserID    int    `form:"user_id"`
    Team      string `form:"team"`
    StartDate string `form:"start_date"`
    EndDate   string `form:"end_date"`
    Status    string `form:"status"`
    Page      int    `form:"page"`
    PageSize  int    `form:"page_size"`
}