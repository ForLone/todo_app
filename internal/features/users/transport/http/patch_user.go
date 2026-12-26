package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_request "github.com/ForLone/practice_more/internal/core/transport/http/request"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
	core_http_types "github.com/ForLone/practice_more/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"    swaggertype:"string" example:"Ivan Ivanov"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number" swaggertype:"string" example:"+79998887766"`
}


func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("FullName can't be null")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100 {
			return fmt.Errorf("FullName must be between 3 and 100 symbols")
		}
	}
	if r.PhoneNumber.Set {
		if r.PhoneNumber.Value != nil {
			phoneNumLen := len([]rune(*r.PhoneNumber.Value))
			if phoneNumLen < 10 || phoneNumLen > 15 {
				return fmt.Errorf("'PhoneNumber' must be between 10 and 15")
			}
			if !strings.HasPrefix(*r.PhoneNumber.Value, "+") {
				return fmt.Errorf("'PhoneNumber' must start with symbol '+'")
			}
		}
	}
	return nil
}

type PatchUserResponse UserDTOResponse

// PatchUser    godoc
// @Summary     Изменить пользователя
// @Description Изменить пользователя из БД
// @Description ### Логика обновления полей (Three-state logic):
// @Description 1. **Поле не передано**: Поле `phone_number` игнорируется, значение в БД не меняется
// @Description 2. **Явно передано значение**: `"phone_number":"+79998887766"` - устанавливается новый номер пользователю в БД
// @Description 3. **Передан null**: `"phone_number":null` - очищает поле `phone_number` в БД
// @Description Ограничение: `full_name` не может быть выставлен `null`
// @Tags        users
// @Accept		json
// @Produce     json
// @Param       id path int true "ID пользователя"
// @Param       request body PatchUserRequest true "Patch тело запроса"
// @Success     200 {object} GetUserResponse "Успешное изменение пользователей"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Not found"
// @Failure     409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /users/{id} [patch]
func (h *UsersHttpHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	id, err := core_http_request.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get UserID path value")
		return
	}

	var patchStruct PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &patchStruct); err != nil {
		responseHandler.ErrorResponse(err, "failed to Decode and validate HTTP request")
		return
	}
	userPatch := UserPatchFromRequest(patchStruct)

	userDomain, err := h.usersService.PatchUser(ctx, id, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to patch user",
		)
		return
	}
	usersDTO := PatchUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JsonResponse(usersDTO, http.StatusOK)

}

func UserPatchFromRequest(r PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(r.FullName.ToDomain(), r.PhoneNumber.ToDomain())
}
