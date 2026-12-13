package main

import (
	"context"
	"database/sql"
	"fmt"
)

type ProductRepository struct {
	db *sql.DB
}

func (repository *ProductRepository) GetAll(ctx context.Context) ([]Product, error) {
	rows, err := repository.db.QueryContext(ctx,
		"SELECT Id, Name, Description, Price, Stock FROM dbo.Products ORDER BY Id")
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (repository *ProductRepository) GetByID(ctx context.Context, id int) (*Product, error) {
	var product Product
	err := repository.db.QueryRowContext(ctx,
		"SELECT Id, Name, Description, Price, Stock FROM dbo.Products WHERE Id = @p1", id).
		Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock)
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (repository *ProductRepository) Create(ctx context.Context, product Product) (int, error) {
	var id int
	err := repository.db.QueryRowContext(ctx,
		`INSERT INTO dbo.Products (Name, Description, Price, Stock)
		 OUTPUT INSERTED.Id
		 VALUES (@p1, @p2, @p3, @p4)`,
		product.Name, product.Description, product.Price, product.Stock).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert product: %w", err)
	}

	return id, nil
}

func (repository *ProductRepository) Update(ctx context.Context, id int, product Product) (bool, error) {
	result, err := repository.db.ExecContext(ctx,
		"UPDATE dbo.Products SET Name = @p1, Description = @p2, Price = @p3, Stock = @p4 WHERE Id = @p5",
		product.Name, product.Description, product.Price, product.Stock, id)
	if err != nil {
		return false, fmt.Errorf("update product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get updated row count: %w", err)
	}
	return rowsAffected > 0, nil
}

func (repository *ProductRepository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM dbo.Products WHERE Id = @p1", id)
	if err != nil {
		return false, fmt.Errorf("delete product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get deleted row count: %w", err)
	}
	return rowsAffected > 0, nil
}
