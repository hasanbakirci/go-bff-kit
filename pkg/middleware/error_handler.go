package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"go-bff-kit/internal/common"
	"go-bff-kit/internal/errorx"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func GlobalErrorHandler(l *logrus.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		var appErr *errorx.AppError
		var code string
		var msg string
		var status int

		if errors.As(err, &appErr) {
			status = appErr.StatusCode
			code = string(appErr.Code)
			msg = appErr.Message
		} else if he, ok := err.(*echo.HTTPError); ok {
			status = he.Code
			code = "HTTP_ERROR"
			msg = fmt.Sprintf("%v", he.Message)
		} else {
			status = http.StatusInternalServerError
			code = string(errorx.ErrCodeInternal)
			msg = "Internal Server Error"
			// Log unknown errors as detailed as possible
			l.WithFields(logrus.Fields{"msg": "Unhandled error", "error": err.Error()}).Error("global error handler")
		}

		// Send standardized response
		resp := common.ErrorResponse(msg, code)
		if reqID, ok := c.Get(RequestIDContextKey).(string); ok {
			resp.RequestID = reqID
		}

		if err := c.JSON(status, resp); err != nil {
			l.WithFields(logrus.Fields{"msg": "Failed to send error response", "error": err.Error()}).Error("global error handler")
		}
	}
}
