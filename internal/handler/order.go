package handler

import (
	"net/http"
	"strings"

	"github.com/kakarotDevs/mygoilerplate/internal/ctxkeys"
	"github.com/kakarotDevs/mygoilerplate/internal/service"
	"github.com/kakarotDevs/mygoilerplate/internal/ui"
	"github.com/kakarotDevs/mygoilerplate/internal/ui/pages"
)

type OrderHandler struct {
	cartService  *service.CartService
	orderService *service.OrderService
}

func NewOrderHandler(cartService *service.CartService, orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		cartService:  cartService,
		orderService: orderService,
	}
}

func (h *OrderHandler) CheckoutPage(w http.ResponseWriter, r *http.Request) {
	cart := h.cartService.GetCart(r)
	if cart == nil || len(cart.Lines) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	ui.Render(w, r, pages.Checkout(cart))
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	cart := h.cartService.GetCart(r)
	if cart == nil || len(cart.Lines) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	customerName := strings.TrimSpace(r.FormValue("customer_name"))
	email := strings.TrimSpace(r.FormValue("email"))
	address1 := strings.TrimSpace(r.FormValue("address_line1"))
	address2 := strings.TrimSpace(r.FormValue("address_line2"))
	city := strings.TrimSpace(r.FormValue("city"))
	state := strings.TrimSpace(r.FormValue("state"))
	postalCode := strings.TrimSpace(r.FormValue("postal_code"))
	country := strings.TrimSpace(r.FormValue("country"))

	if customerName == "" || email == "" || address1 == "" || city == "" || state == "" || postalCode == "" || country == "" {
		ui.Render(w, r, pages.Checkout(cart))
		return
	}

	order, err := h.orderService.CreateFromCart(cart, customerName, email, address1, address2, city, state, postalCode, country, ctxkeys.User(r.Context()))
	if err != nil {
		ui.Render(w, r, pages.Checkout(cart))
		return
	}

	h.cartService.Clear(w)

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/checkout/confirmation/"+order.ID)
		w.WriteHeader(http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/checkout/confirmation/"+order.ID, http.StatusSeeOther)
}

func (h *OrderHandler) ConfirmationPage(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	order, items, err := h.orderService.ByID(orderID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		ui.Render(w, r, pages.NotFound())
		return
	}

	ui.Render(w, r, pages.OrderConfirmation(order, items))
}

func (h *OrderHandler) OrdersPage(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	orders, err := h.orderService.OrdersByUserID(user.ID)
	if err != nil {
		http.Error(w, "Failed to load orders", http.StatusInternalServerError)
		return
	}

	ui.Render(w, r, pages.Orders(orders))
}

func (h *OrderHandler) OrderDetailPage(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	orderID := r.PathValue("id")
	order, items, err := h.orderService.ByID(orderID)
	if err != nil || order.UserID == nil || *order.UserID != user.ID {
		w.WriteHeader(http.StatusNotFound)
		ui.Render(w, r, pages.NotFound())
		return
	}

	ui.Render(w, r, pages.OrderDetail(order, items))
}
