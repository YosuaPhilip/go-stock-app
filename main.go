package main

import (
	//"context"
	//"fmt"
	"log"
	"os"

	"go-stock-app/db"
	//"go-stock-app/models"
	//"go-stock-app/repositories"

	"go-stock-app/handlers"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	os.Setenv("DATABASE_URL", "postgres://UserGolang:PassGolang@localhost:5432/ProjectGolang?sslmode=disable")

	if err := db.InitDB(); err != nil {
		log.Fatal("DB init failed:", err)
	}

	// stocks, err := repositories.GetAllStocks(context.Background())

	// if err != nil {
	// 	log.Fatal("Query failed:", err)
	// }

	// for _, s := range stocks {
	// 	fmt.Printf("Stock: %v\n", s)
	// }

	// // stock1 := &models.Stock{
	// // 	Name:     "Garam Yodium",
	// // 	Quantity: 100,
	// // 	Price:    2500.25,
	// // }

	// // err = repositories.InsertStock(context.Background(), stock1)

	// // if err != nil {
	// // 	log.Fatal("Insert failed:", err)
	// // }

	// // stock2 := &models.Stock{
	// // 	ID:       1,
	// // 	Name:     "Biskuit Keju",
	// // 	Quantity: 90,
	// // 	Price:    2800.50,
	// // }

	// // err = repositories.UpdateStock(context.Background(), stock2)
	// // if err != nil {
	// // 	log.Fatal("Update failed:", err)
	// // }

	// var stock *models.Stock

	// stock, err = repositories.GetStockById(context.Background(), 1)

	// if err != nil {
	// 	log.Fatal("Get by ID failed:", err)
	// }

	// fmt.Print("Stock by ID: ", stock)

	// // err = repositories.DeleteStock(context.Background(), 3)
	// // if err != nil {
	// // 	log.Fatal("Delete failed:", err)
	// // }

	r := mux.NewRouter()

	r.HandleFunc("/stocks", handlers.GetAllStocks).Methods("GET")
	r.HandleFunc("/stocks/{id}", handlers.GetStockByID).Methods("GET")
	r.HandleFunc("/stocks", handlers.CreateStock).Methods("POST")
	r.HandleFunc("/stocks/{id}", handlers.UpdateStock).Methods("PUT")
	r.HandleFunc("/stocks/{id}", handlers.DeleteStock).Methods("DELETE")

	log.Println("Server is running on port 8082")
	http.ListenAndServe(":8082", r)

}
