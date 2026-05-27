package request

type LoginReq struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type CreateUserReq struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
    RealName string `json:"real_name" binding:"required"`
    Email    string `json:"email"`
    Team     string `json:"team"`
    Role     string `json:"role" binding:"required,oneof=employee hrbp admin"`
}

type UpdateUserReq struct {
    RealName string `json:"real_name"`
    Email    string `json:"email"`
    Team     string `json:"team"`
    Role     string `json:"role"`
    Status   int    `json:"status"`
}

type ListUserReq struct {
    Role     string `form:"role"`
    Team     string `form:"team"`
    Page     int    `form:"page"`
    PageSize int    `form:"page_size"`
}