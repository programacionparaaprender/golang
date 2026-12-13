package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type productStore interface {
	GetAll(ctx context.Context) ([]Product, error)
	GetByID(ctx context.Context, id int) (*Product, error)
	Create(ctx context.Context, product Product) (int, error)
	Update(ctx context.Context, id int, product Product) (bool, error)
	Delete(ctx context.Context, id int) (bool, error)
}

type ProductHandler struct {
	repository productStore
}

func NewProductHandler(repository productStore) *ProductHandler {
	return &ProductHandler{repository: repository}
}

func (handler *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := handler.repository.GetAll(r.Context())
	if err != nil {
		log.Printf("get all products: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to retrieve products")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (handler *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProductID(w, r)
	if !ok {
		return
	}

	product, err := handler.repository.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Product with ID "+strconv.Itoa(id)+" not found")
		return
	}
	if err != nil {
		log.Printf("get product %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Failed to retrieve product")
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (handler *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeProductRequest(w, r)
	if !ok {
		return
	}

	product := productFromRequest(request)
	id, err := handler.repository.Create(r.Context(), product)
	if err != nil {
		log.Printf("create product: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}
	product.ID = id
	w.Header().Set("Location", "/api/products/"+strconv.Itoa(id))
	writeJSON(w, http.StatusCreated, product)
}

func (handler *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProductID(w, r)
	if !ok {
		return
	}

	request, ok := decodeProductRequest(w, r)
	if !ok {
		return
	}

	updated, err := handler.repository.Update(r.Context(), id, productFromRequest(request))
	if err != nil {
		log.Printf("update product %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Failed to update product")
		return
	}
	if !updated {
		writeError(w, http.StatusNotFound, "Product with ID "+strconv.Itoa(id)+" not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (handler *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProductID(w, r)
	if !ok {
		return
	}

	deleted, err := handler.repository.Delete(r.Context(), id)
	if err != nil {
		log.Printf("delete product %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "Product with ID "+strconv.Itoa(id)+" not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseProductID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "Product ID must be a positive integer")
		return 0, false
	}
	return id, true
}

func decodeProductRequest(w http.ResponseWriter, r *http.Request) (ProductRequest, bool) {
	var request ProductRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON request body")
		return ProductRequest{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "Request body must contain a single JSON object")
		return ProductRequest{}, false
	}

	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		writeError(w, http.StatusBadRequest, "Name is required")
		return ProductRequest{}, false
	}
	if request.Price < 0 {
		writeError(w, http.StatusBadRequest, "Price cannot be negative")
		return ProductRequest{}, false
	}
	if request.Stock < 0 {
		writeError(w, http.StatusBadRequest, "Stock cannot be negative")
		return ProductRequest{}, false
	}
	return request, true
}

func productFromRequest(request ProductRequest) Product {
	return Product{
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Stock:       request.Stock,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
