package web_transport

import (
	"net/http"

	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
)

func (h *WebHttpHandler) GetMainPage(w 	http.ResponseWriter, r *http.Request){
	logger := core_logger.FromContext(r.Context())
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, w)
	if r.URL.Path != "/"{
		responseHandler.ErrorResponse(core_errors.ErrNotFound, "Page not found")
		return
	}
	html, err := h.webService.GetMainPage()
	if err != nil{
		responseHandler.ErrorResponse(
			err,
			"failed to get index.html for main page",
		)
		return
	}
	responseHandler.HTMLResponse(html)

}