package entities

const (
	StatusCreated   = "Created"
	StatusPaid      = "Paid"
	StatusCancelled = "Cancelled"
)

type Order struct{
	ID int
	ProductID int
	Qty int
	TotalPrice float64
	Status string
}