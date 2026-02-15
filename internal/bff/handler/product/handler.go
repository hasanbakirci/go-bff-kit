package product

import (
	"net/http"
	"strconv"

	"go-bff-kit/internal/common"
	"go-bff-kit/internal/errorx"
	"go-bff-kit/internal/service/product"

	"github.com/labstack/echo/v4"
)

const (
	ErrInvalidProductID = "Invalid product ID"

	MsgMobileDetailsRetrieved = "Mobile details retrieved successfully"
	MsgWebDetailsRetrieved    = "Web details retrieved successfully"
	MsgProductsRetrieved      = "Products retrieved successfully"
)

type Handler struct {
	service *product.Service
}

func NewHandler(service *product.Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetMobile godoc
// @Summary      Get mobile product details
// @Description  Get aggregated product details for mobile application
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  response.MobileResponseWrapper
// @Failure      400  {object}  errorx.AppError
// @Failure      500  {object}  errorx.AppError
// @Router       /mobile/products/{id} [get]
func (h *Handler) GetMobile(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return errorx.NewBadRequest(ErrInvalidProductID)
	}

	resp, err := h.service.GetMobileDetails(c.Request().Context(), id)
	if err != nil {
		return err
	}

	response := common.SuccessResponse[*product.MobileResponse](resp, MsgMobileDetailsRetrieved)
	return c.JSON(http.StatusOK, response)
}

// GetWeb godoc
// @Summary      Get web product details
// @Description  Get aggregated product details for web application including seller info
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  response.WebResponseWrapper
// @Failure      400  {object}  errorx.AppError
// @Failure      500  {object}  errorx.AppError
// @Router       /web/products/{id} [get]
func (h *Handler) GetWeb(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return errorx.NewBadRequest(ErrInvalidProductID)
	}

	resp, err := h.service.GetWebDetails(c.Request().Context(), id)
	if err != nil {
		return err
	}

	response := common.SuccessResponse[*product.WebResponse](resp, MsgWebDetailsRetrieved)
	return c.JSON(http.StatusOK, response)
}

// GetProducts godoc
// @Summary      List products
// @Description  Get a list of all products
// @Tags         products
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.ProductListResponseWrapper
// @Failure      500  {object}  errorx.AppError
// @Router       /products [get]
func (h *Handler) GetProducts(c echo.Context) error {
	resp, err := h.service.ListProducts(c.Request().Context())
	if err != nil {
		return err
	}

	response := common.SuccessResponse[[]product.Product](resp, MsgProductsRetrieved)
	return c.JSON(http.StatusOK, response)
}
