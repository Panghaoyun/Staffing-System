package request

type CreateProjectClockReq struct {
    UserID       int     `json:"user_id" binding:"required"`
    UserName     string  `json:"user_name" binding:"required"`
    Team         string  `json:"team"`
    ProjectID    int     `json:"project_id" binding:"required"`
    ProjectName  string  `json:"project_name" binding:"required"`
    ClockDate    string  `json:"clock_date" binding:"required"`
    WorkType     string  `json:"work_type"`
    StartTime    *string `json:"start_time"`
    EndTime      *string `json:"end_time"`
    WorkHours    float64 `json:"work_hours" binding:"required"`
    WorkContent  string  `json:"work_content" binding:"required"`
    Status       string  `json:"status"`
    Remark       string  `json:"remark"`
}

type UpdateProjectClockReq struct {
    WorkType    string  `json:"work_type"`
    StartTime   *string `json:"start_time"`
    EndTime     *string `json:"end_time"`
    WorkHours   float64 `json:"work_hours"`
    WorkContent string  `json:"work_content"`
    Status      string  `json:"status"`
    Remark      string  `json:"remark"`
}

type ListProjectClockReq struct {
    UserID    int    `form:"user_id"`
    Team      string `form:"team"`
    ProjectID int    `form:"project_id"`
    StartDate string `form:"start_date"`
    EndDate   string `form:"end_date"`
    Page      int    `form:"page"`
    PageSize  int    `form:"page_size"`
}