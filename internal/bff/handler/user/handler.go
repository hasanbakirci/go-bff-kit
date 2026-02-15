package user

import (
	"net/http"
	"strconv"

	"go-bff-kit/internal/common"
	"go-bff-kit/internal/errorx"
	"go-bff-kit/internal/service/user"

	"github.com/labstack/echo/v4"
)

const (
	ErrInvalidUserID = "Invalid user ID"

	MsgUserRetrieved  = "User retrieved successfully"
	MsgUsersRetrieved = "Users retrieved successfully"
)

type Handler struct {
	service *user.Service
}

func NewHandler(service *user.Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetUser godoc
// @Summary      Get user details
// @Description  Get user details by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  response.UserResponseWrapper
// @Failure      400  {object}  errorx.AppError
// @Failure      500  {object}  errorx.AppError
// @Router       /users/{id} [get]
func (h *Handler) GetUser(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return errorx.NewBadRequest(ErrInvalidUserID)
	}

	res, err := h.service.GetUser(c.Request().Context(), id)
	if err != nil {
		return err
	}

	response := common.SuccessResponse[*user.User](res, MsgUserRetrieved)
	return c.JSON(http.StatusOK, response)
}

// ListUsers godoc
// @Summary      List users
// @Description  Get a list of all users
// @Tags         users
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.UserListResponseWrapper
// @Failure      500  {object}  errorx.AppError
// @Router       /users [get]
func (h *Handler) ListUsers(c echo.Context) error {
	res, err := h.service.ListUsers(c.Request().Context())
	if err != nil {
		return err
	}

	response := common.SuccessResponse[[]user.User](res, MsgUsersRetrieved)
	return c.JSON(http.StatusOK, response)
}
