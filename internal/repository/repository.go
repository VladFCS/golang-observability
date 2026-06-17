package repository

import (
	"fmt"
	"sync"

	"observability-lab/internal/domain"
)

type Repository interface {
	GetOrderByID(id string) (domain.Order, error)
	GetOrders() ([]domain.Order, error)
	CreateOrder(order domain.Order) (domain.Order, error)
}

type memoryRepository struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewMemoryRepository() Repository {
	return &memoryRepository{
		orders: make(map[string]domain.Order),
	}
}

func (r *memoryRepository) GetOrderByID(id string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[id]
	if !ok {
		return domain.Order{}, fmt.Errorf("order with ID %s not found", id)
	}

	return order, nil
}

func (r *memoryRepository) GetOrders() ([]domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]domain.Order, 0, len(r.orders))
	for _, order := range r.orders {
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *memoryRepository) CreateOrder(order domain.Order) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if order.ID == "" {
		return domain.Order{}, fmt.Errorf("order ID is required")
	}

	r.orders[order.ID] = order

	return order, nil
}
