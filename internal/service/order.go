package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kakarotDevs/mygoilerplate/internal/model"
	"github.com/kakarotDevs/mygoilerplate/internal/repository"
)

type OrderService struct {
	repo repository.OrderRepository
}

func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) CreateFromCart(cart *model.Cart, customerName, email, address1, address2, city, state, postalCode, country string, user *model.User) (*model.Order, error) {
	if cart == nil || len(cart.Lines) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	now := time.Now()
	order := &model.Order{
		ID:           uuid.New().String(),
		Email:        email,
		CustomerName: customerName,
		AddressLine1: address1,
		AddressLine2: address2,
		City:         city,
		State:        state,
		PostalCode:   postalCode,
		Country:      country,
		Status:       model.OrderStatusPending,
		Subtotal:     cart.Subtotal,
		Tax:          cart.Tax,
		Shipping:     cart.Shipping,
		Total:        cart.Total,
		Currency:     cart.Currency,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if user != nil {
		order.UserID = &user.ID
	}

	items := []*model.OrderItem{}
	for _, line := range cart.Lines {
		items = append(items, &model.OrderItem{
			ID:        uuid.New().String(),
			OrderID:   order.ID,
			ProductID: line.Product.ID,
			Name:      line.Product.Name,
			Quantity:  line.Quantity,
			UnitPrice: line.Product.PriceCents,
			LineTotal: line.LineTotal,
		})
	}

	if err := s.repo.Create(order, items); err != nil {
		return nil, err
	}

	return order, nil
}

func (s *OrderService) ByID(id string) (*model.Order, []*model.OrderItem, error) {
	return s.repo.ByID(id)
}

func (s *OrderService) OrdersByUserID(userID string) ([]*model.Order, error) {
	return s.repo.ListByUserID(userID)
}
