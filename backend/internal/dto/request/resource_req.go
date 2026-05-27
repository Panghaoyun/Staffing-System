package request

type CreateResourceReq struct {
    ResourceName string `json:"resource_name" binding:"required"`
    ResourceType string `json:"resource_type" binding:"required"`
    Location     string `json:"location"`
    Capacity     int    `json:"capacity"`
    Status       string `json:"status"`
    Description  string `json:"description"`
}

type UpdateResourceReq struct {
    ResourceName string `json:"resource_name"`
    ResourceType string `json:"resource_type"`
    Location     string `json:"location"`
    Capacity     int    `json:"capacity"`
    Status       string `json:"status"`
    Description  string `json:"description"`
}

type CreateBookingReq struct {
    ResourceID   int    `json:"resource_id" binding:"required"`
    ResourceName string `json:"resource_name" binding:"required"`
    BookDate     string `json:"book_date" binding:"required"`
    TimeSlot     string `json:"time_slot" binding:"required"`
    Purpose      string `json:"purpose" binding:"required"`
    Remark       string `json:"remark"`
}

type ListBookingReq struct {
    ResourceID int    `form:"resource_id"`
    UserID     int    `form:"user_id"`
    StartDate  string `form:"start_date"`
    EndDate    string `form:"end_date"`
    Page       int    `form:"page"`
    PageSize   int    `form:"page_size"`
}

type ListResourceLogReq struct {
    ResourceID int    `form:"resource_id"`
    StartDate  string `form:"start_date"`
    EndDate    string `form:"end_date"`
    Page       int    `form:"page"`
    PageSize   int    `form:"page_size"`
}