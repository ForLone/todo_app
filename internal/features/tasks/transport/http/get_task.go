package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_request "github.com/ForLone/practice_more/internal/core/transport/http/request"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
)

type GetTaskResponse TaskDTOResponse

// DeleteTask   godoc
// @Summary     Получить задачу
// @Description Получить задачу из БД
// @Tags        tasks
// @Produce     json
// @Param       id path int true "ID задачи"
// @Success     200 {object} GetTaskResponse "Успешное получение задачи"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Not Found"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [get]
func (h *TaskHTTPHandler) GetTask(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)
	id, err := core_http_request.GetIntPathValues(r, "id")

	if err != nil{
		responseHandler.ErrorResponse(err, "failed to get UserID path value")
		return
	}

	task, err := h.tasksService.GetTask(ctx, id)

	if err != nil{
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	response := GetTaskResponse(taskDTOFromDomain(task))
	responseHandler.JsonResponse(response, http.StatusOK)
}