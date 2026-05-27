package repository

import (
	"database/sql"

	"staffing-system/internal/model"
	"staffing-system/pkg/db"
)

type ProjectRepository struct{}

func NewProjectRepository() *ProjectRepository {
	return &ProjectRepository{}
}

func (r *ProjectRepository) List(status string) ([]*model.Project, error) {
	query := `SELECT id, project_name, project_code, description, status, start_date, end_date, created_at 
              FROM projects`
	args := []interface{}{}

	if status != "" {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC"

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []*model.Project{}
	for rows.Next() {
		project := &model.Project{}
		err := rows.Scan(&project.ID, &project.ProjectName, &project.ProjectCode, &project.Description,
			&project.Status, &project.StartDate, &project.EndDate, &project.CreatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, nil
}

func (r *ProjectRepository) GetByID(id int) (*model.Project, error) {
	query := `SELECT id, project_name, project_code, description, status, start_date, end_date, created_at 
              FROM projects WHERE id = ?`
	project := &model.Project{}
	err := db.DB.QueryRow(query, id).Scan(&project.ID, &project.ProjectName, &project.ProjectCode,
		&project.Description, &project.Status, &project.StartDate, &project.EndDate, &project.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return project, err
}
