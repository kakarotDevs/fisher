package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/kakarotDevs/mygoilerplate/internal/model"
)

const (
	cartCookieName   = "cart"
	cartCookieMaxAge = 86400 * 30
)

type CartService struct {
	secret      []byte
	shopService *ShopService
}

func NewCartService(secret string, shopService *ShopService) *CartService {
	return &CartService{
		secret:      []byte(secret),
		shopService: shopService,
	}
}

func (s *CartService) GetCart(r *http.Request) *model.Cart {
	items := s.readItems(r)
	return s.buildCart(items)
}

func (s *CartService) AddItem(w http.ResponseWriter, r *http.Request, productID string, quantity int) *model.Cart {
	items := s.readItems(r)
	if quantity < 1 {
		quantity = 1
	}

	updated := false
	for i, item := range items {
		if item.ProductID == productID {
			items[i].Quantity += quantity
			updated = true
			break
		}
	}
	if !updated {
		items = append(items, model.CartItem{ProductID: productID, Quantity: quantity})
	}

	s.writeItems(w, items)
	return s.buildCart(items)
}

func (s *CartService) UpdateItem(w http.ResponseWriter, r *http.Request, productID string, quantity int) *model.Cart {
	items := s.readItems(r)
	filtered := items[:0]
	for _, item := range items {
		if item.ProductID != productID {
			filtered = append(filtered, item)
			continue
		}
		if quantity > 0 {
			filtered = append(filtered, model.CartItem{ProductID: item.ProductID, Quantity: quantity})
		}
	}

	s.writeItems(w, filtered)
	return s.buildCart(filtered)
}

func (s *CartService) RemoveItem(w http.ResponseWriter, r *http.Request, productID string) *model.Cart {
	items := s.readItems(r)
	filtered := items[:0]
	for _, item := range items {
		if item.ProductID != productID {
			filtered = append(filtered, item)
		}
	}

	s.writeItems(w, filtered)
	return s.buildCart(filtered)
}

func (s *CartService) Clear(w http.ResponseWriter) {
	s.writeItems(w, []model.CartItem{})
}

func (s *CartService) readItems(r *http.Request) []model.CartItem {
	cookie, err := r.Cookie(cartCookieName)
	if err != nil || cookie.Value == "" {
		return []model.CartItem{}
	}

	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return []model.CartItem{}
	}

	payload := parts[0]
	signature := parts[1]
	if !s.verifySignature(payload, signature) {
		return []model.CartItem{}
	}

	decoded, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return []model.CartItem{}
	}

	var items []model.CartItem
	if err := json.Unmarshal(decoded, &items); err != nil {
		return []model.CartItem{}
	}

	return items
}

func (s *CartService) writeItems(w http.ResponseWriter, items []model.CartItem) {
	payload, err := json.Marshal(items)
	if err != nil {
		return
	}

	encoded := base64.RawURLEncoding.EncodeToString(payload)
	signature := s.sign(encoded)
	value := encoded + "." + signature

	http.SetCookie(w, &http.Cookie{
		Name:     cartCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   cartCookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(time.Second * cartCookieMaxAge),
	})
}

func (s *CartService) sign(payload string) string {
	h := hmac.New(sha256.New, s.secret)
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *CartService) verifySignature(payload, signature string) bool {
	expected := s.sign(payload)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *CartService) buildCart(items []model.CartItem) *model.Cart {
	lines := []model.CartLine{}
	subtotal := 0
	currency := "usd"

	for _, item := range items {
		product, err := s.shopService.ProductByID(item.ProductID)
		if err != nil {
			continue
		}
		if item.Quantity < 1 {
			continue
		}
		lineTotal := product.PriceCents * item.Quantity
		lines = append(lines, model.CartLine{
			Product:   product,
			Quantity:  item.Quantity,
			LineTotal: lineTotal,
		})
		subtotal += lineTotal
		currency = product.Currency
	}

	shipping := 0
	tax := 0
	total := subtotal + shipping + tax

	return &model.Cart{
		Lines:    lines,
		Subtotal: subtotal,
		Tax:      tax,
		Shipping: shipping,
		Total:    total,
		Currency: currency,
	}
}
