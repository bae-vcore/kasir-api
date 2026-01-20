package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

var products = []Product{
	{ID: 1, Name: "Indomie", Price: 1000, Stock: 100},
	{ID: 2, Name: "Kopi Susu", Price: 500, Stock: 50},
}

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"message": "successfully get data",
		})
	})

	// get products
	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(products)
		} else if r.Method == "POST" {
			var product Product
			err := json.NewDecoder(r.Body).Decode(&product)
			if err != nil {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}

			product.ID = len(products) + 1
			products = append(products, product)
			json.NewEncoder(w).Encode(product)
		}
	})

	// product detail
	http.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getProductById(w, r)
		} else if r.Method == "PUT" {
			updateProduct(w, r)
		} else if r.Method == "DELETE" {
			deleteProductById(w, r)
		}

	})

	fmt.Println("server listening at port 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("error running server", err)
	}
}

func getProductById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	for _, p := range products {
		if p.ID == id {
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	http.Error(w, "product not found", http.StatusNotFound)

}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	var product Product
	err = json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}
	fmt.Println("product :", product)

	for i, p := range products {
		if p.ID == id {
			products[i].Name = product.Name
			products[i].Price = product.Price
			products[i].Stock = product.Stock
			json.NewEncoder(w).Encode(p)
		}
	}

	http.Error(w, "product not found", http.StatusNotFound)

}

func deleteProductById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	var temp []Product
	for _, p := range products {
		if p.ID != id {
			temp = append(temp, p)
		}
	}
	json.NewEncoder(w).Encode(temp)
}
