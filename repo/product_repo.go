package repo

import (
	"errors"
	"order/entities"
)

type ProductRepo struct {
	prd []entities.Product
	index map[int]int
	lastID int
}

func NewProductRepo() *ProductRepo {
	return &ProductRepo{
		prd: []entities.Product{},
		index: make(map[int]int),
		lastID: 0,
	}
}

func (p *ProductRepo) AddProduct(product entities.Product) (entities.Product, error) {
	p.lastID++
	product.ID = p.lastID

	p.prd = append(p.prd, product)
	p.index[product.ID] = len(p.prd) -1

	return product, nil
}

func (p *ProductRepo) GetProductByID(id int) (*entities.Product, error) {
	idx, ok := p.index[id]
	if !ok {
		return nil, errors.New("Product not found")
	}

	return &p.prd[idx], nil
}

func (p *ProductRepo) GetAllProducts() []entities.Product {
	return p.prd
}

func (p *ProductRepo) DeactivateProduct(id int) error {
	idx, ok := p.index[id]
	if !ok {
		return errors.New("Product not found")
	}

	p.prd[idx].Active = false
	return nil
}

func (p *ProductRepo) UpdateStock(id int, qty int) error {
	idx, ok := p.index[id]
	if !ok {
		return errors.New("Product not found")
	}

	p.prd[idx].Stock += qty
	return nil
}

