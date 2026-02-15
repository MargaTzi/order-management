package service

import (
	"errors"
	"order/entities"
	"order/repo"
)

type OrderService interface {
	AddOrder(order entities.Order) (entities.Order, error)
	GetAllOrders() []entities.Order
	GetByIDOrder(id int) (*entities.Order, error)
	CancelOrder(id int) error
	PayOrder(id int) error
}

type OrderServiceImpl struct {
	repo *repo.OrderRepo
	productRepo *repo.ProductRepo
}

func NewOrderService(r *repo.OrderRepo, pr *repo.ProductRepo) OrderService {
	return &OrderServiceImpl{
		repo: r,
		productRepo: pr,
	}
}

func (o *OrderServiceImpl) GetAllOrders() []entities.Order{
	return o.repo.GetAllOrders()
}

func (o *OrderServiceImpl) GetByIDOrder(id int) (*entities.Order, error) {
	return o.repo.GetOrderByID(id)
}

func (o *OrderServiceImpl) AddOrder(order entities.Order) (entities.Order, error) {
	if order.ProductID <= 0 {
		return entities.Order{}, errors.New("Product ID invalid")
	}

	if order.Qty <= 0 {
		return entities.Order{}, errors.New("Quantity must be greater than zero")
	}

	data, err := o.productRepo.GetProductByID(order.ProductID)
	if err != nil {
		return entities.Order{}, err
	}

	if !data.Active {
		return  entities.Order{}, errors.New("Produk Inactive")
	}
	if data.Stock < order.Qty {
		return  entities.Order{}, errors.New("Stok tidak mencukupi")
	}

	o.productRepo.UpdateStock(order.ProductID, -order.Qty)

	total := float64(order.Qty) * data.Price
	order.TotalPrice = total
	order.Status = entities.StatusCreated
	return o.repo.AddOrder(order)

}

func (o *OrderServiceImpl) CancelOrder(id int) error {
	data , err := o.repo.GetOrderByID(id)
	if err != nil {
		return err
	}

	if data.Status == entities.StatusCancelled {
		return errors.New("Order sudah dibatalkan")
	}

	if data.Status == entities.StatusPaid {
		return errors.New("Order sudah selesai, tidak bisa dibatalkan")
	}
	
	err = o.productRepo.UpdateStock(data.ProductID, data.Qty)
	if err != nil {
		return err
	}

	data.Status = entities.StatusCancelled

	return nil
}

func (o *OrderServiceImpl) PayOrder(id int) error {
	data , err := o.repo.GetOrderByID(id)
	if err != nil {
		return err
	}

	if data.Status == entities.StatusCancelled {
		return errors.New("Order sudah dibatalkan")
	}

	if data.Status != entities.StatusCreated {
		return errors.New("Order hanya bisa dibayar jika status Created")
	}

	data.Status = entities.StatusPaid

	return nil
}