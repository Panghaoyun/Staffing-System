package rest

import (
    "encoding/json"
    "net/http"
    "staffing-system/internal/middleware"
    "staffing-system/internal/model"
    "staffing-system/internal/service"
    "strconv"
)

type ResourceHandler struct {
    resourceService *service.ResourceService
}

func NewResourceHandler() *ResourceHandler {
    return &ResourceHandler{
        resourceService: service.NewResourceService(),
    }
}

// 资源管理
func (h *ResourceHandler) CreateResource(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "只有管理员可以创建资源"})
        return
    }
    
    var resource model.Resource
    if err := json.NewDecoder(r.Body).Decode(&resource); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }
    
    if err := h.resourceService.CreateResource(&resource); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    // 记录日志
    h.resourceService.AddResourceLog(&model.ResourceLog{
        ResourceID:   resource.ID,
        ResourceName: resource.ResourceName,
        Action:       "创建",
        OperatorID:   claims.UserID,
        OperatorName: claims.RealName,
        AfterData:    resource,
    })
    
    writeJSON(w, http.StatusCreated, resource)
}

func (h *ResourceHandler) ListResources(w http.ResponseWriter, r *http.Request) {
    resourceType := r.URL.Query().Get("resource_type")
    page := getIntParam(r, "page", 1)
    pageSize := getIntParam(r, "page_size", 20)
    
    resources, total, err := h.resourceService.ListResources(resourceType, page, pageSize)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, map[string]interface{}{
        "list":  resources,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *ResourceHandler) UpdateResource(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "只有管理员可以修改资源"})
        return
    }
    
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    if id == 0 {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
        return
    }
    
    // 获取旧数据
    oldResource, _ := h.resourceService.GetResourceByID(id)
    
    var resource model.Resource
    if err := json.NewDecoder(r.Body).Decode(&resource); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }
    resource.ID = id
    
    if err := h.resourceService.UpdateResource(&resource); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    // 记录日志
    h.resourceService.AddResourceLog(&model.ResourceLog{
        ResourceID:   resource.ID,
        ResourceName: resource.ResourceName,
        Action:       "修改",
        OperatorID:   claims.UserID,
        OperatorName: claims.RealName,
        BeforeData:   oldResource,
        AfterData:    resource,
    })
    
    writeJSON(w, http.StatusOK, resource)
}

func (h *ResourceHandler) DeleteResource(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "只有管理员可以删除资源"})
        return
    }
    
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    if id == 0 {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
        return
    }
    
    oldResource, _ := h.resourceService.GetResourceByID(id)
    
    if err := h.resourceService.DeleteResource(id); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    h.resourceService.AddResourceLog(&model.ResourceLog{
        ResourceID:   id,
        ResourceName: oldResource.ResourceName,
        Action:       "删除",
        OperatorID:   claims.UserID,
        OperatorName: claims.RealName,
        BeforeData:   oldResource,
    })
    
    writeJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}

// 资源预约
func (h *ResourceHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    
    var booking model.ResourceBooking
    if err := json.NewDecoder(r.Body).Decode(&booking); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求参数"})
        return
    }
    
    booking.UserID = claims.UserID
    booking.UserName = claims.RealName
    booking.Status = "已预约"
    
    if err := h.resourceService.CreateBooking(&booking); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    h.resourceService.AddResourceLog(&model.ResourceLog{
        ResourceID:   booking.ResourceID,
        ResourceName: booking.ResourceName,
        Action:       "预约",
        OperatorID:   claims.UserID,
        OperatorName: claims.RealName,
        AfterData:    booking,
    })
    
    writeJSON(w, http.StatusCreated, booking)
}

func (h *ResourceHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    
    var resourceID, userID *int
    if rid := r.URL.Query().Get("resource_id"); rid != "" {
        id, _ := strconv.Atoi(rid)
        resourceID = &id
    }
    
    if claims.Role == "employee" {
        uid := claims.UserID
        userID = &uid
    } else if uid := r.URL.Query().Get("user_id"); uid != "" {
        id, _ := strconv.Atoi(uid)
        userID = &id
    }
    
    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")
    page := getIntParam(r, "page", 1)
    pageSize := getIntParam(r, "page_size", 20)
    
    bookings, total, err := h.resourceService.ListBookings(resourceID, userID, startDate, endDate, page, pageSize)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, map[string]interface{}{
        "list":  bookings,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *ResourceHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    if id == 0 {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少ID参数"})
        return
    }
    
    if err := h.resourceService.UpdateBookingStatus(id, "已取消"); err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    h.resourceService.AddResourceLog(&model.ResourceLog{
        Action:     "取消预约",
        OperatorID: claims.UserID,
        OperatorName: claims.RealName,
    })
    
    writeJSON(w, http.StatusOK, map[string]string{"message": "取消成功"})
}

// 资源日志
func (h *ResourceHandler) ListResourceLogs(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserFromContext(r)
    if claims.Role != "admin" && claims.Role != "hrbp" {
        writeJSON(w, http.StatusForbidden, map[string]string{"error": "权限不足"})
        return
    }
    
    var resourceID *int
    if rid := r.URL.Query().Get("resource_id"); rid != "" {
        id, _ := strconv.Atoi(rid)
        resourceID = &id
    }
    
    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")
    page := getIntParam(r, "page", 1)
    pageSize := getIntParam(r, "page_size", 20)
    
    logs, total, err := h.resourceService.ListResourceLogs(resourceID, startDate, endDate, page, pageSize)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
        return
    }
    
    writeJSON(w, http.StatusOK, map[string]interface{}{
        "list":  logs,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func getIntParam(r *http.Request, key string, defaultValue int) int {
    val := r.URL.Query().Get(key)
    if val == "" {
        return defaultValue
    }
    i, err := strconv.Atoi(val)
    if err != nil {
        return defaultValue
    }
    return i
}