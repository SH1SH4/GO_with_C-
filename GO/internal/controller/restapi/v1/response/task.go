package response

import "GO_with_C++/internal/entity"

type TaskList struct {
	Tasks []entity.Task `json:"tasks"`
	Total int           `json:"total" example:"42"`
}
