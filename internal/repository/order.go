package repository

import (
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/kakarotDevs/mygoilerplate/internal/model"
)

var (
	ErrOrderNotFound = errors.New("order not found")
)

type OrderRepository interface {
	Create(order *model.Order, items []*model.OrderItem) error
	ByID(id string) (*model.Order, []*model.OrderItem, error)
	ListByUserID(userID string) ([]*model.Order, error)
}

type orderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *model.Order, items []*model.OrderItem) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}

	orderQuery := `
		INSERT INTO orders (
			id, user_id, email, customer_name, address_line1, address_line2,
			city, state, postal_code, country, status, subtotal, tax, shipping,
			total, currency, paid_at, fulfilled_at, tracking_number, carrier, notes,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21,
			$22, $23
		)`

	_, err = tx.Exec(
		orderQuery,
		order.ID,
		order.UserID,
		order.Email,
		order.CustomerName,
		order.AddressLine1,
		order.AddressLine2,
		order.City,
		order.State,
		order.PostalCode,
		order.Country,
		order.Status,
		order.Subtotal,
		order.Tax,
		order.Shipping,
		order.Total,
		order.Currency,
		order.PaidAt,
		order.FulfilledAt,
		order.TrackingNumber,
		order.Carrier,
		order.Notes,
		order.CreatedAt,
		order.UpdatedAt,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	itemQuery := `
		INSERT INTO order_items (
			id, order_id, product_id, name, quantity, unit_price, line_total
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	for _, item := range items {
		_, err = tx.Exec(
			itemQuery,
			item.ID,
			item.OrderID,
			item.ProductID,
			item.Name,
			item.Quantity,
			item.UnitPrice,
			item.LineTotal,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *orderRepository) ByID(id string) (*model.Order, []*model.OrderItem, error) {
	order := &model.Order{}
	query := `SELECT * FROM orders WHERE id = $1`

	err := r.db.Get(order, query, id)
	if err == sql.ErrNoRows {
		return nil, nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	items := []*model.OrderItem{}
	itemsQuery := `SELECT * FROM order_items WHERE order_id = $1 ORDER BY id ASC`
	if err := r.db.Select(&items, itemsQuery, id); err != nil {
		return nil, nil, err
	}

	return order, items, nil
}

func (r *orderRepository) ListByUserID(userID string) ([]*model.Order, error) {
	orders := []*model.Order{}
	query := `SELECT * FROM orders WHERE user_id = $1 ORDER BY created_at DESC`

	err := r.db.Select(&orders, query, userID)
	if err != nil {
		return nil, err
	}
	return orders, nil
}
