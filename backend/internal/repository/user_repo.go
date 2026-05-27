package repository

import (
	"database/sql"
	"fmt"

	"staffing-system/internal/model"
	"staffing-system/pkg/db"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *model.User) (int, error) {
	query := `INSERT INTO users (username, password, real_name, email, team, role, status) 
              VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := db.DB.Exec(query, user.Username, user.Password, user.RealName, user.Email, user.Team, user.Role, user.Status)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return int(id), err
}

func (r *UserRepository) GetByID(id int) (*model.User, error) {
	query := `SELECT id, username, real_name, email, team, role, status, created_at, updated_at 
              FROM users WHERE id = ?`
	user := &model.User{}
	err := db.DB.QueryRow(query, id).Scan(
		&user.ID, &user.Username, &user.RealName, &user.Email, &user.Team,
		&user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	query := `SELECT id, username, password, real_name, email, team, role, status, created_at, updated_at 
              FROM users WHERE username = ?`
	user := &model.User{}
	err := db.DB.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.Password, &user.RealName, &user.Email,
		&user.Team, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) List(role string, team string, page, pageSize int) ([]*model.User, int, error) {
	offset := (page - 1) * pageSize
	where := "WHERE 1=1"
	args := []interface{}{}

	if role != "" {
		where += " AND role = ?"
		args = append(args, role)
	}
	if team != "" {
		where += " AND team = ?"
		args = append(args, team)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", where)
	var total int
	err := db.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`SELECT id, username, real_name, email, team, role, status, created_at, updated_at 
                          FROM users %s LIMIT ? OFFSET ?`, where)
	args = append(args, pageSize, offset)

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []*model.User{}
	for rows.Next() {
		user := &model.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.RealName, &user.Email, &user.Team,
			&user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, nil
}

func (r *UserRepository) Update(user *model.User) error {
	query := `UPDATE users SET real_name = ?, email = ?, team = ?, role = ?, status = ? WHERE id = ?`
	_, err := db.DB.Exec(query, user.RealName, user.Email, user.Team, user.Role, user.Status, user.ID)
	return err
}

func (r *UserRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := db.DB.Exec(query, id)
	return err
}
