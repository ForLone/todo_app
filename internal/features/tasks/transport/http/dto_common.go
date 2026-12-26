package tasks_transport_http

import (
	"time"

	"github.com/ForLone/practice_more/internal/core/domain"
)

type TaskDTOResponse struct {
	ID           int        `json:"id"             example:"1"`
	Version      int        `json:"version"        example:"1"`
	Title        string     `json:"title"          example:"Домашка"`
	Description  *string    `json:"description"    example:"Сделать домашку"`
	Completed    bool       `json:"completed"      example:"false"`
	Created_at   time.Time  `json:"created_at"     example:"01.01.2000"`
	Completed_at *time.Time `json:"completed_at"   example:"01.01.2000"`
	AuthorUserId int        `json:"author_user_id" example:"1"`
}

func taskDTOFromDomain(task domain.Task) TaskDTOResponse {
	return TaskDTOResponse{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		Completed:    task.Completed,
		Created_at:   task.Created_at,
		Completed_at: task.Completed_at,
		AuthorUserId: task.AuthorUserId,
	}
}

func taskDTOFromDomains(tasks []domain.Task) []TaskDTOResponse {
	dtos := make([]TaskDTOResponse, len(tasks))
	for i, task := range tasks {
		dtos[i] = taskDTOFromDomain(task)
	}
	return dtos
}
