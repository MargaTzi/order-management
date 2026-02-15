package service

import (
	"errors"
	"order/entities"
	"order/repo"
)

type ProductService interface {
	AddProduct(product entities.Product) (entities.Product, error)
	GetAllProducts() []entities.Product
	GetByIDProduct(id int) (*entities.Product, error)
	DeactivateProduct(id int) error
	UpdateStock(id int, qty int) error
}

type ProductServiceImpl struct {
	repo *repo.ProductRepo
}

func NewProductService(r *repo.ProductRepo) ProductService {
	return &ProductServiceImpl{
		repo: r,
	}
}

func (p *ProductServiceImpl) GetAllProducts() []entities.Product {
	return p.repo.GetAllProducts()
}

func (p *ProductServiceImpl) AddProduct(product entities.Product) (entities.Product, error) {
	if product.Name == "" {
		return  entities.Product{}, errors.New("Product name cannot be empty")
	}
	if product.Price <= 0 {
		return  entities.Product{}, errors.New("Product price must be greater than zero")
	}
	if product.Stock < 0 {
		return  entities.Product{}, errors.New("Product stock cannot be negative")
	}

	product.Active = true

	return p.repo.AddProduct(product)
}

func (p *ProductServiceImpl) GetByIDProduct(id int) (*entities.Product, error) {
	return p.repo.GetProductByID(id)
}

func (p *ProductServiceImpl) DeactivateProduct(id int) error {
	return p.repo.DeactivateProduct(id)
}
func (p *ProductServiceImpl) UpdateStock(id int, qty int) error {
	data, err := p.repo.GetProductByID(id)
	if err != nil {
		return err
	}
	if data.Stock + qty < 0 {
		return errors.New("Stok tidak mencukupi")
	}

	return p.repo.UpdateStock(id, qty)
}