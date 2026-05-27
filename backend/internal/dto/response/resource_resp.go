package response

import "time"

type ResourceResp struct {
    ID           int       `json:"id"`
    ResourceName string    `json:"resource_name"`
    ResourceType string    `json:"resource_type"`
    Location     string    `json:"location"`
    Capacity     int       `json:"capacity"`
    Status       string    `json:"status"`
    Description  string    `json:"description"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type ResourceBookingResp struct {
    ID           int       `json:"id"`
    ResourceID   int       `json:"resource_id"`
    ResourceName string    `json:"resource_name"`
    UserID       int       `json:"user_id"`
    UserName     string    `json:"user_name"`
    BookDate     string    `json:"book_date"`
    TimeSlot     string    `json:"time_slot"`
    StartTime    *string   `json:"start_time"`
    EndTime      *string   `json:"end_time"`
    Purpose      string    `json:"purpose"`
    Status       string    `json:"status"`
    Remark       string    `json:"remark"`
    CreatedAt    time.Time `json:"created_at"`
}

type ResourceLogResp struct {
    ID           int         `json:"id"`
    ResourceID   int         `json:"resource_id"`
    ResourceName string      `json:"resource_name"`
    Action       string      `json:"action"`
    OperatorName string      `json:"operator_name"`
    BeforeData   interface{} `json:"before_data"`
    AfterData    interface{} `json:"after_data"`
    CreatedAt    time.Time   `json:"created_at"`
}

type ListResourceResp struct {
    List  []ResourceResp `json:"list"`
    Total int            `json:"total"`
    Page  int            `json:"page"`
    Size  int            `json:"size"`
}

type ListBookingResp struct {
    List  []ResourceBookingResp `json:"list"`
    Total int                   `json:"total"`
    Page  int                   `json:"page"`
    Size  int                   `json:"size"`
}

type ListResourceLogResp struct {
    List  []ResourceLogResp `json:"list"`
    Total int               `json:"total"`
    Page  int               `json:"page"`
    Size  int               `json:"size"`
}