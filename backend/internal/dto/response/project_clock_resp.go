package response

import "time"

type ProjectClockRecordResp struct {
    ID          int       `json:"id"`
    UserID      int       `json:"user_id"`
    UserName    string    `json:"user_name"`
    Team        string    `json:"team"`
    ProjectID   int       `json:"project_id"`
    ProjectName string    `json:"project_name"`
    ClockDate   string    `json:"clock_date"`
    WorkType    string    `json:"work_type"`
    StartTime   *string   `json:"start_time"`
    EndTime     *string   `json:"end_time"`
    WorkHours   float64   `json:"work_hours"`
    WorkContent string    `json:"work_content"`
    Status      string    `json:"status"`
    Remark      string    `json:"remark"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type ProjectResp struct {
    ID          int    `json:"id"`
    ProjectName string `json:"project_name"`
    ProjectCode string `json:"project_code"`
    Description string `json:"description"`
    Status      string `json:"status"`
}

type ListProjectClockResp struct {
    List  []ProjectClockRecordResp `json:"list"`
    Total int                      `json:"total"`
    Page  int                      `json:"page"`
    Size  int                      `json:"size"`
}