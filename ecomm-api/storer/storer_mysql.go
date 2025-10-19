package storer

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type MySqlStorer struct {
	db *sqlx.DB
}

func NewMySqlStorer(db *sqlx.DB) *MySqlStorer {
	return &MySqlStorer{db: db}
}

func (ms *MySqlStorer) CreateProduct(ctx context.Context, p *Product) (*Product, error) {
	res, err := ms.db.NamedExecContext(
		ctx,
		"INSERT INTO products (name, image, category, description, rating, num_reviews, price, count_in_stock) VALUES (:name, :image, :category, :description, :rating, :num_reviews, :price, :count_in_stock)",
		p)
	if err != nil {
		return nil, fmt.Errorf("error inserting product: %v", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error getting last inserted id: %v", err)
	}
	p.ID = id
	return p, nil
}

func (ms *MySqlStorer) GetProduct(ctx context.Context, id int64) (*Product, error) {
	var p Product
	err := ms.db.GetContext(ctx, &p, "SELECT * FROM products WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("error getting product: %v", err)
	}
	return &p, nil
}

func (ms *MySqlStorer) ListProducts(ctx context.Context) ([]*Product, error) {
	var products []*Product
	err := ms.db.SelectContext(ctx, &products, "SELECT * FROM products")
	if err != nil {
		return nil, fmt.Errorf("error getting products: %v", err)
	}
	return products, nil
}

func (ms *MySqlStorer) UpdateProduct(ctx context.Context, p *Product) (*Product, error) {
	_, err := ms.db.NamedExecContext(ctx, "UPDATE products SET name=:name, image=:image, category=:category, description=:description, rating=:rating, num_reviews=:num_reviews, price=:price, count_in_stock=:count_in_stock WHERE id=:id", p)
	if err != nil {
		return nil, fmt.Errorf("error updating product: %v", err)
	}
	return p, nil
}

func (ms *MySqlStorer) DeleteProduct(ctx context.Context, id int64) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM products WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting product: %v", err)
	}
	return nil
}
