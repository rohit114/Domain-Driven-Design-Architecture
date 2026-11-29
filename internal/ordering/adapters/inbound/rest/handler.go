// Package rest is the Gin driving adapter for Ordering.
package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/shop/internal/ordering/application/ports/inbound"
	"github.com/yourorg/shop/internal/ordering/domain"
	"github.com/yourorg/shop/internal/shared/kernel"
)

type Handler struct {
	place inbound.PlaceOrderUseCase
	get   inbound.GetOrderUseCase
	log   *slog.Logger
}

func NewHandler(place inbound.PlaceOrderUseCase, get inbound.GetOrderUseCase, log *slog.Logger) *Handler {
	return &Handler{place: place, get: get, log: log}
}

// Register mounts the Ordering routes on the given router.
func (h *Handler) Register(r gin.IRouter) {
	v1 := r.Group("/api/v1/orders")
	v1.POST("", h.placeOrder)
	v1.GET("/:id", h.getOrder)
}

func (h *Handler) placeOrder(c *gin.Context) {
	var req placeOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid json body"})
		return
	}
	view, err := h.place.PlaceOrder(c.Request.Context(), req.toCommand())
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toResponse(view))
}

func (h *Handler) getOrder(c *gin.Context) {
	view, err := h.get.GetOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toResponse(view))
}

func (h *Handler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrEmptyOrder),
		errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrMixedCurrency),
		errors.Is(err, kernel.ErrInvalidMoney):
		c.JSON(http.StatusUnprocessableEntity, errorResponse{Error: err.Error()})
	default:
		h.log.Error("ordering request failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
	}
}
