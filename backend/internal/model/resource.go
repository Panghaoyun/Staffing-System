package model

import "time"

type Resource struct {
    ID           int       `json:"id" db:"id"`
    ResourceName string    `json:"resource_name" db:"resource_name"`
    ResourceType string    `json:"resource_type" db:"resource_type"`
    Location     string    `json:"location" db:"location"`
    Capacity     int       `json:"capacity" db:"capacity"`
    Status       string    `json:"status" db:"status"`
    Description  string    `json:"description" db:"description"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type ResourceBooking struct {
    ID           int       `json:"id" db:"id"`
    ResourceID   int       `json:"resource_id" db:"resource_id"`
    ResourceName string    `json:"resource_name" db:"resource_name"`
    UserID       int       `json:"user_id" db:"user_id"`
    UserName     string    `json:"user_name" db:"user_name"`
    BookDate     string    `json:"book_date" db:"book_date"`
    TimeSlot     string    `json:"time_slot" db:"time_slot"`
    StartTime    *string   `json:"start_time" db:"start_time"`
    EndTime      *string   `json:"end_time" db:"end_time"`
    Purpose      string    `json:"purpose" db:"purpose"`
    Status       string    `json:"status" db:"status"`
    Remark       string    `json:"remark" db:"remark"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type ResourceLog struct {
    ID           int         `json:"id" db:"id"`
    ResourceID   int         `json:"resource_id" db:"resource_id"`
    ResourceName string      `json:"resource_name" db:"resource_name"`
    Action       string      `json:"action" db:"action"`
    OperatorID   int         `json:"operator_id" db:"operator_id"`
    OperatorName string      `json:"operator_name" db:"operator_name"`
    BeforeData   interface{} `json:"before_data" db:"before_data"`
    AfterData    interface{} `json:"after_data" db:"after_data"`
    IPAddress    string      `json:"ip_address" db:"ip_address"`
    CreatedAt    time.Time   `json:"created_at" db:"created_at"`
}