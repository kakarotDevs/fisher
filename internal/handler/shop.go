package handler

import (
	"net/http"

	"github.com/kakarotDevs/mygoilerplate/internal/service"
	"github.com/kakarotDevs/mygoilerplate/internal/ui"
	"github.com/kakarotDevs/mygoilerplate/internal/ui/pages"
)

type ShopHandler struct {
	shopService *service.ShopService
}

func NewShopHandler(shopService *service.ShopService) *ShopHandler {
	return &ShopHandler{shopService: shopService}
}

func (h *ShopHandler) ShowShop(w http.ResponseWriter, r *http.Request) {
	products, err := h.shopService.Products()
	if err != nil {
		http.Error(w, "Failed to load shop", http.StatusInternalServerError)
		return
	}

	categories, _ := h.shopService.Categories()

	ui.Render(w, r, pages.ShopIndex(products, categories))
}

func (h *ShopHandler) ShowProduct(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	product, err := h.shopService.ProductBySlug(slug)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		ui.Render(w, r, pages.NotFound())
		return
	}

	ui.Render(w, r, pages.ShopProduct(product))
}
