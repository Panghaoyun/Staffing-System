package repository

import (
    "database/sql"
    "encoding/json"
    "staffing-system/internal/model"
    "staffing-system/pkg/db"
)

type ResourceRepository struct{}

func NewResourceRepository() *ResourceRepository {
    return &ResourceRepository{}
}

// 资源管理
func (r *ResourceRepository) CreateResource(resource *model.Resource) error {
    query := `INSERT INTO resources (resource_name, resource_type, location, capacity, status, description) 
              VALUES (?, ?, ?, ?, ?, ?)`
    result, err := db.DB.Exec(query, resource.ResourceName, resource.ResourceType, 
        resource.Location, resource.Capacity, resource.Status, resource.Description)
    if err != nil {
        return err
    }
    id, _ := result.LastInsertId()
    resource.ID = int(id)
    return nil
}

func (r *ResourceRepository) GetResourceByID(id int) (*model.Resource, error) {
    query := `SELECT id, resource_name, resource_type, location, capacity, status, description, created_at, updated_at 
              FROM resources WHERE id = ?`
    resource := &model.Resource{}
    err := db.DB.QueryRow(query, id).Scan(&resource.ID, &resource.ResourceName, &resource.ResourceType,
        &resource.Location, &resource.Capacity, &resource.Status, &resource.Description,
        &resource.CreatedAt, &resource.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return resource, err
}

func (r *ResourceRepository) ListResources(resourceType string, page, pageSize int) ([]*model.Resource, int, error) {
    offset := (page - 1) * pageSize
    conditions := []string{"1=1"}
    args := []interface{}{}
    
    if resourceType != "" {
        conditions = append(conditions, "resource_type = ?")
        args = append(args, resourceType)
    }
    
    whereClause := ""
    for i, cond := range conditions {
        if i > 0 {
            whereClause += " AND "
        }
        whereClause += cond
    }
    
    countQuery := "SELECT COUNT(*) FROM resources WHERE " + whereClause
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    query := `SELECT id, resource_name, resource_type, location, capacity, status, description, created_at, updated_at 
              FROM resources WHERE ` + whereClause + ` ORDER BY id DESC LIMIT ? OFFSET ?`
    args = append(args, pageSize, offset)
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    resources := []*model.Resource{}
    for rows.Next() {
        r := &model.Resource{}
        err := rows.Scan(&r.ID, &r.ResourceName, &r.ResourceType, &r.Location, &r.Capacity,
            &r.Status, &r.Description, &r.CreatedAt, &r.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        resources = append(resources, r)
    }
    return resources, total, nil
}

func (r *ResourceRepository) UpdateResource(resource *model.Resource) error {
    query := `UPDATE resources SET resource_name = ?, resource_type = ?, location = ?, capacity = ?, status = ?, description = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
    _, err := db.DB.Exec(query, resource.ResourceName, resource.ResourceType, resource.Location,
        resource.Capacity, resource.Status, resource.Description, resource.ID)
    return err
}

func (r *ResourceRepository) DeleteResource(id int) error {
    query := `DELETE FROM resources WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}

// 资源预约
func (r *ResourceRepository) CreateBooking(booking *model.ResourceBooking) error {
    query := `INSERT INTO resource_bookings 
              (resource_id, resource_name, user_id, user_name, book_date, time_slot, start_time, end_time, purpose, status, remark) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, booking.ResourceID, booking.ResourceName, booking.UserID, booking.UserName,
        booking.BookDate, booking.TimeSlot, booking.StartTime, booking.EndTime, booking.Purpose, booking.Status, booking.Remark)
    return err
}

func (r *ResourceRepository) ListBookings(resourceID *int, userID *int, startDate, endDate string, page, pageSize int) ([]*model.ResourceBooking, int, error) {
    offset := (page - 1) * pageSize
    conditions := []string{"1=1"}
    args := []interface{}{}
    
    if resourceID != nil {
        conditions = append(conditions, "resource_id = ?")
        args = append(args, *resourceID)
    }
    if userID != nil {
        conditions = append(conditions, "user_id = ?")
        args = append(args, *userID)
    }
    if startDate != "" {
        conditions = append(conditions, "book_date >= ?")
        args = append(args, startDate)
    }
    if endDate != "" {
        conditions = append(conditions, "book_date <= ?")
        args = append(args, endDate)
    }
    
    whereClause := ""
    for i, cond := range conditions {
        if i > 0 {
            whereClause += " AND "
        }
        whereClause += cond
    }
    
    countQuery := "SELECT COUNT(*) FROM resource_bookings WHERE " + whereClause
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    query := `SELECT id, resource_id, resource_name, user_id, user_name, book_date, time_slot, 
              start_time, end_time, purpose, status, remark, created_at, updated_at 
              FROM resource_bookings WHERE ` + whereClause + ` ORDER BY book_date DESC, start_time LIMIT ? OFFSET ?`
    args = append(args, pageSize, offset)
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    bookings := []*model.ResourceBooking{}
    for rows.Next() {
        b := &model.ResourceBooking{}
        err := rows.Scan(&b.ID, &b.ResourceID, &b.ResourceName, &b.UserID, &b.UserName,
            &b.BookDate, &b.TimeSlot, &b.StartTime, &b.EndTime, &b.Purpose, &b.Status, &b.Remark,
            &b.CreatedAt, &b.UpdatedAt)
        if err != nil {
            return nil, 0, err
        }
        bookings = append(bookings, b)
    }
    return bookings, total, nil
}

func (r *ResourceRepository) UpdateBookingStatus(id int, status string) error {
    query := `UPDATE resource_bookings SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
    _, err := db.DB.Exec(query, status, id)
    return err
}

func (r *ResourceRepository) DeleteBooking(id int) error {
    query := `DELETE FROM resource_bookings WHERE id = ?`
    _, err := db.DB.Exec(query, id)
    return err
}

// 资源日志
func (r *ResourceRepository) AddResourceLog(log *model.ResourceLog) error {
    beforeJSON, _ := json.Marshal(log.BeforeData)
    afterJSON, _ := json.Marshal(log.AfterData)
    
    query := `INSERT INTO resource_logs 
              (resource_id, resource_name, action, operator_id, operator_name, before_data, after_data, ip_address) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := db.DB.Exec(query, log.ResourceID, log.ResourceName, log.Action, log.OperatorID,
        log.OperatorName, string(beforeJSON), string(afterJSON), log.IPAddress)
    return err
}

func (r *ResourceRepository) ListResourceLogs(resourceID *int, startDate, endDate string, page, pageSize int) ([]*model.ResourceLog, int, error) {
    offset := (page - 1) * pageSize
    conditions := []string{"1=1"}
    args := []interface{}{}
    
    if resourceID != nil {
        conditions = append(conditions, "resource_id = ?")
        args = append(args, *resourceID)
    }
    if startDate != "" {
        conditions = append(conditions, "created_at >= ?")
        args = append(args, startDate)
    }
    if endDate != "" {
        conditions = append(conditions, "created_at <= ?")
        args = append(args, endDate+" 23:59:59")
    }
    
    whereClause := ""
    for i, cond := range conditions {
        if i > 0 {
            whereClause += " AND "
        }
        whereClause += cond
    }
    
    countQuery := "SELECT COUNT(*) FROM resource_logs WHERE " + whereClause
    var total int
    err := db.DB.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    query := `SELECT id, resource_id, resource_name, action, operator_id, operator_name, 
              before_data, after_data, ip_address, created_at 
              FROM resource_logs WHERE ` + whereClause + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
    args = append(args, pageSize, offset)
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    logs := []*model.ResourceLog{}
    for rows.Next() {
        l := &model.ResourceLog{}
        var beforeJSON, afterJSON []byte
        err := rows.Scan(&l.ID, &l.ResourceID, &l.ResourceName, &l.Action, &l.OperatorID,
            &l.OperatorName, &beforeJSON, &afterJSON, &l.IPAddress, &l.CreatedAt)
        if err != nil {
            return nil, 0, err
        }
        json.Unmarshal(beforeJSON, &l.BeforeData)
        json.Unmarshal(afterJSON, &l.AfterData)
        logs = append(logs, l)
    }
    return logs, total, nil
}