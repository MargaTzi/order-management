package repo

import (
	"errors"
	"order/entities"
)

type OrderRepo struct {
	order []entities.Order
	index map[int]int
	lastID int
}

func NewOrderRepo() *OrderRepo {
	return  &OrderRepo{
		order: []entities.Order{},
		index: make(map[int]int),
		lastID: 0,
	}
}

func (o *OrderRepo) AddOrder(order entities.Order) (entities.Order, error) {
	o.lastID++
	order.ID = o.lastID

	o.order = append(o.order, order)
	o.index[order.ID] = len(o.order) -1

	return order, nil
}

func (o *OrderRepo) GetAllOrders() []entities.Order {
	return o.order
}

func (o *OrderRepo) GetOrderByID(id int) (*entities.Order, error) {
	idx, ok := o.index[id]
	if !ok {
		return nil, errors.New("Order not found")
	}
	return &o.order[idx], nil
}

// func (o *OrderRepo) CancelOrder(id int) error {
// 	idx, ok := o.index[id]
// 	if !ok {
// 		return errors.New("Order not found")
// 	}

// 	o.order[idx].Status = "Cancelled"
// 	return nil
// }