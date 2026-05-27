package response

import "time"

type UserResp struct {
    ID        int       `json:"id"`
    Username  string    `json:"username"`
    RealName  string    `json:"real_name"`
    Email     string    `json:"email"`
    Team      string    `json:"team"`
    Role      string    `json:"role"`
    Status    int       `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}

type LoginResp struct {
    Token string   `json:"token"`
    User  UserResp `json:"user"`
}

type ListUserResp struct {
    List  []UserResp `json:"list"`
    Total int        `json:"total"`
    Page  int        `json:"page"`
    Size  int        `json:"size"`
}