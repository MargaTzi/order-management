package main

import (
	"fmt"
	"order/entities"
	"order/repo"
	"order/service"
)

func main() {
	fmt.Println("Order Management")
	defer func ()  {
		cek := recover()
		if cek != nil {
			fmt.Println("Terjadi kesalahan:", cek)
		}
		fmt.Println("Selesai")
	}()

	repoProduct := repo.NewProductRepo()
	repoOrder := repo.NewOrderRepo()

	serviceProduct := service.NewProductService(repoProduct)
	serviceOrder := service.NewOrderService(repoOrder, repoProduct)

	for {
		fmt.Println("==== Menu ====")
		fmt.Println("1. Add Product")
		fmt.Println("2. List Products")
		fmt.Println("3. Search Product by ID")
		fmt.Println("4. Deactivate Product")
		fmt.Println("5. Update Product Stock")
		fmt.Println("6. Add Order")
		fmt.Println("7. List Orders")
		fmt.Println("8. Search Order by ID")
		fmt.Println("9. Cancel Order")
		fmt.Println("10. Pay Order")
		fmt.Println("11. Exit")

		var choice int
		fmt.Print("Choose an option: ")
		_, err := fmt.Scanln(&choice)
		if err != nil {
			fmt.Println("Invalid input, please enter a number.")
			continue
		}

		switch choice {
		case 1:
			var name string
			var price float64
			var stock int
			fmt.Print("Enter product name: ")
			fmt.Scanln(&name)
			fmt.Print("Enter product price: ")
			fmt.Scanln(&price)
			fmt.Print("Enter product stock: ")
			fmt.Scanln(&stock)
			product, err := serviceProduct.AddProduct(entities.Product{
				Name:  name,
				Price: price,
				Stock: stock,
			})
			if err != nil {
				fmt.Println("Error adding product:", err)
				break
			}
			fmt.Println("Product added:", product)
		case 2:
			products := serviceProduct.GetAllProducts()
			if len(products) == 0 {
				fmt.Println("No products available.")
			}
			for _, p := range products {
				fmt.Println(p)
			}
		case 3:
			var id int
			fmt.Print("Enter product ID: ")
			fmt.Scanln(&id)
			product, err := serviceProduct.GetByIDProduct(id)
			if err != nil {
				fmt.Println("Error", err)
				break
			}
			fmt.Println("Product found:", *product)
		case 4:
			var id int
			fmt.Print("Enter product ID to deactivate: ")
			fmt.Scanln(&id)
			err := serviceProduct.DeactivateProduct(id)
			if err != nil {
				fmt.Println("Error deactivating product:", err)
				break
			}
			fmt.Println("Product deactivated successfully.")
		case 5:
			var id, qty int
			fmt.Print("Enter product ID: ")
			fmt.Scanln(&id)
			fmt.Print("Enter quantity to update: ")
			fmt.Scanln(&qty)
			err := serviceProduct.UpdateStock(id, qty)
			if err != nil {
				fmt.Println("Error updating stock:", err)
				break
			}
			fmt.Println("Stock updated successfully.")
		case 6:
			var productID, qty int
			fmt.Print("Enter product ID for the order: ")
			fmt.Scanln(&productID)
			fmt.Print("Enter quantity: ")
			fmt.Scanln(&qty)
			order, err := serviceOrder.AddOrder(entities.Order{
				ProductID: productID,
				Qty:       qty,
			})
			if err != nil {
				fmt.Println("Error adding order:", err)
				break
			}
			fmt.Println("Order added:", order)
		case 7:
			orders := serviceOrder.GetAllOrders()
			if len(orders) == 0 {
				fmt.Println("No orders available.")
			}
			for _, o := range orders {
				fmt.Println(o)
			}
		case 8:
			var id int
			fmt.Print("Enter order ID: ")
			fmt.Scanln(&id)
			order, err := serviceOrder.GetByIDOrder(id)
			if err != nil {
				fmt.Println("Error", err)
				break
			}
			fmt.Println("Order found:", *order)
		case 9:
			var id int
			fmt.Print("Enter order ID to cancel: ")
			fmt.Scanln(&id)
			err := serviceOrder.CancelOrder(id)
			if err != nil {
				fmt.Println("Error cancelling order:", err)
				break
			}
			fmt.Println("Order cancelled successfully.")
		case 10:
			var id int
			fmt.Print("Enter order ID to pay: ")
			fmt.Scanln(&id)
			err := serviceOrder.PayOrder(id)
			if err != nil {
				fmt.Println("Error paying order:", err)
				break
			}
			fmt.Println("Order paid successfully.")
		case 11:
			fmt.Println("Exiting the program.")
			return
		default:
			fmt.Println("Invalid choice, please try again.")
		}
	}
}