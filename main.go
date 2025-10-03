package main

import (
	"go-web-native/config"
	categorycontrollers "go-web-native/controllers/categoryControllers"
	"go-web-native/controllers/homeControllers"
	productcontrollers "go-web-native/controllers/productControllers"
	"log"
	"net/http"
)

func main() {
	config.ConnectDb()

	//Homepage
	http.HandleFunc("/", homeControllers.Welcome)

	//categories
	http.HandleFunc("/categories", categorycontrollers.Index)
	http.HandleFunc("/categories/add", categorycontrollers.Add)
	http.HandleFunc("/categories/edit", categorycontrollers.Edit)
	http.HandleFunc("/categories/delete", categorycontrollers.Delete)

	//products
	http.HandleFunc("/products", productcontrollers.Index)
	http.HandleFunc("/products/detail", productcontrollers.Detail)
	http.HandleFunc("/products/add", productcontrollers.Add)
	http.HandleFunc("/products/edit", productcontrollers.Edit)
	http.HandleFunc("/products/delete", productcontrollers.Delete)

	log.Println("Server starting on :8080")
	http.ListenAndServe(":8080", nil)
}
