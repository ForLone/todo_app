package tasks_transport_http

import (
	"fmt"
	"net/http"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_request "github.com/ForLone/practice_more/internal/core/transport/http/request"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
	core_http_types "github.com/ForLone/practice_more/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullable[string] `json:"title"       swaggertype:"string" example:"Домашка"`
	Description core_http_types.Nullable[string] `json:"description" swaggertype:"string" example:"Сделать домашку"`
	Completed   core_http_types.Nullable[bool]   `json:"completed"   swaggertype:"string" example:"false"`
}

func (t *PatchTaskRequest) Validate() error {
	if t.Title.Set {
		if t.Title.Value == nil {
			return fmt.Errorf("Title cant be empty")
		}
		titleLen := len([]rune(*t.Title.Value))
		if titleLen < 1 || titleLen > 1000 {
			return fmt.Errorf("invalid 'title' length = %d; %w", titleLen, core_errors.ErrInvalidArgument)
		}
	}
	if t.Description.Set {
		if t.Description.Value != nil {
			descriptionLen := len([]rune(*t.Description.Value))
			if descriptionLen < 1 || descriptionLen > 1000 {
				return fmt.Errorf("invalid 'description' length = %d; %w", descriptionLen, core_errors.ErrInvalidArgument)
			}
		}
	}
	if t.Completed.Set {
		if t.Completed.Value == nil {
			return fmt.Errorf("`Completed` cant be `nil`: %w", core_errors.ErrInvalidArgument)
		}
	}
	return nil
}

type PatchTaskResponse TaskDTOResponse

// DeleteTask   godoc
// @Summary     Изменить задачу
// @Description Изменить задачу в БД
// @Description ### Логика обновления полей(Three-State logic)
// @Description 1: **Поле не передано**: Поле `description` игнорируется, значение в БД не меняется
// @Description 2. **Явно передано значение**: `"description":"Утром в 7 утра сделаю зарядку"` - устанавливается новое описание задачи в БД
// @Description 3. **Передан null**: `"description":null` - очищает поле `description` в БД
// @Description Ограничение: `title` и `completed` не может быть выставлен `null`
// @Tags        tasks
// @Accepts 	json
// @Produce     json
// @Param       id path int true "ID задачи"
// @Param       request body PatchTaskRequest true "PatchTask тело запроса"
// @Success     200 {object} PatchTaskResponse "Успешное изменение задачи"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Not Found"
// @Failure     409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [patch]
func (h *TaskHTTPHandler) PatchTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)
	
	id, err := core_http_request.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get taskID path value")
		return
	}
	var patchStruct PatchTaskRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &patchStruct); err != nil {
		responseHandler.ErrorResponse(err, "failed to Decode and validate HTTP request")
		return
	}
	taskPatch := taskPatchFromRequest(patchStruct)

	task, err := h.tasksService.PatchTask(ctx, id, taskPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch task")
		return
	}
	taskDTO := PatchTaskResponse(taskDTOFromDomain(task))
	responseHandler.JsonResponse(taskDTO, http.StatusOK)
}

func taskPatchFromRequest(r PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(r.Title.ToDomain(), r.Description.ToDomain(), r.Completed.ToDomain())
}
