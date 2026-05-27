package response

import "time"

type ClockRecordResp struct {
    ID           int       `json:"id"`
    UserID       int       `json:"user_id"`
    UserName     string    `json:"user_name"`
    Team         string    `json:"team"`
    ClockDate    string    `json:"clock_date"`
    WorkType     string    `json:"work_type"`
    ClockInTime  *string   `json:"clock_in_time"`
    ClockOutTime *string   `json:"clock_out_time"`
    WorkHours    float64   `json:"work_hours"`
    Status       string    `json:"status"`
    Remark       string    `json:"remark"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type ListClockResp struct {
    List  []ClockRecordResp `json:"list"`
    Total int               `json:"total"`
    Page  int               `json:"page"`
    Size  int               `json:"size"`
}