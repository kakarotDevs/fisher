package handler

import (
	"net/http"
	"strconv"

	"github.com/kakarotDevs/mygoilerplate/internal/model"
	"github.com/kakarotDevs/mygoilerplate/internal/service"
	"github.com/kakarotDevs/mygoilerplate/internal/ui"
	"github.com/kakarotDevs/mygoilerplate/internal/ui/pages"
)

type CartHandler struct {
	cartService *service.CartService
}

func NewCartHandler(cartService *service.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

func (h *CartHandler) CartPage(w http.ResponseWriter, r *http.Request) {
	cart := h.cartService.GetCart(r)

	if r.Header.Get("HX-Request") == "true" {
		ui.RenderFragment(w, r, pages.Cart(cart), "cart-content")
		return
	}

	ui.Render(w, r, pages.Cart(cart))
}

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	productID := r.FormValue("product_id")
	quantity := parseQuantity(r.FormValue("quantity"))

	cart := h.cartService.AddItem(w, r, productID, quantity)
	respondCart(w, r, cart)
}

func (h *CartHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	quantity := parseQuantity(r.FormValue("quantity"))

	cart := h.cartService.UpdateItem(w, r, productID, quantity)
	respondCart(w, r, cart)
}

func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	cart := h.cartService.RemoveItem(w, r, productID)
	respondCart(w, r, cart)
}

func (h *CartHandler) Clear(w http.ResponseWriter, r *http.Request) {
	h.cartService.Clear(w)
	cart := h.cartService.GetCart(r)
	respondCart(w, r, cart)
}

func respondCart(w http.ResponseWriter, r *http.Request, cart *model.Cart) {
	if r.Header.Get("HX-Request") == "true" {
		ui.RenderFragment(w, r, pages.Cart(cart), "cart-content")
		return
	}

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func parseQuantity(value string) int {
	if value == "" {
		return 1
	}

	qty, err := strconv.Atoi(value)
	if err != nil || qty < 1 {
		return 1
	}
	return qty
}
