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

func (ms *MySqlStorer) ListProducts(ctx context.Context) ([]Product, error) {
	var products []Product
	err := ms.db.SelectContext(ctx, &products, "SELECT * FROM products")
	if err != nil {
		return nil, fmt.Errorf("error getting products: %v", err)
	}
	return products, nil
}

func (ms *MySqlStorer) UpdateProduct(ctx context.Context, p *Product) (*Product, error) {
	_, err := ms.db.NamedExecContext(ctx, "UPDATE products SET name=:name, image=:image, category=:category, description=:description, rating=:rating, num_reviews=:num_reviews, price=:price, count_in_stock=:count_in_stock, updated_at=:updated_at WHERE id=:id", p)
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

func (ms *MySqlStorer) CreateOrder(ctx context.Context, o *Order) (*Order, error) {
	/*
		Start a transaction
			- Insert into orders
			- Insert into order_items
		Commit transaction
		Rollback transaction if error
	*/
	err := ms.execTx(ctx, func(tx *sqlx.Tx) error {
		order, err := createOrder(ctx, tx, o)
		if err != nil {
			return fmt.Errorf("error creating order: %v", err)
		}
		for _, order_item := range order.Items {
			order_item.OrderID = order.ID
			err = createOrderItem(ctx, tx, order_item)
			if err != nil {
				return fmt.Errorf("error creating order item: %v", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error creating order: %v", err)
	}
	return o, nil
}

func createOrder(ctx context.Context, tx *sqlx.Tx, o *Order) (*Order, error) {
	res, err := tx.NamedExecContext(ctx, "INSERT INTO orders (payment_method, tax_price, shipping_price, total_price, user_id) VALUES (:payment_method, :tax_price, :shipping_price, :total_price, :user_id)", o)
	if err != nil {
		return nil, fmt.Errorf("error inserting order: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error getting last inserted id: %v", err)
	}
	o.ID = id
	return o, nil
}

func createOrderItem(ctx context.Context, tx *sqlx.Tx, o OrderItem) error {
	res, err := tx.NamedExecContext(ctx, "INSERT INTO order_items (name, quantity, image, price, product_id, order_id) VALUES (:name, :quantity, :image, :price, :product_id, :order_id)", o)
	if err != nil {
		return fmt.Errorf("error inserting order item: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("error getting last inserted id: %v", err)
	}
	o.ID = id
	return nil
}

func (ms *MySqlStorer) GetOrder(ctx context.Context, userID int64) (*Order, error) {
	var o Order
	err := ms.db.GetContext(ctx, &o, "SELECT * FROM orders WHERE user_id=?", userID)
	if err != nil {
		return nil, fmt.Errorf("error getting order: %v", err)
	}

	var items []OrderItem
	err = ms.db.SelectContext(ctx, &items, "SELECT * FROM order_items WHERE order_id=?", o.ID)
	if err != nil {
		return nil, fmt.Errorf("error getting order: %v", err)
	}
	o.Items = items
	return &o, nil
}

func (ms *MySqlStorer) ListOrders(ctx context.Context) ([]Order, error) {
	var orders []Order
	err := ms.db.SelectContext(ctx, &orders, "SELECT * FROM orders")
	if err != nil {
		return nil, fmt.Errorf("error listing orders: %v", err)
	}

	for i := range orders {
		var items []OrderItem
		err = ms.db.SelectContext(ctx, &items, "SELECT * FROM order_items WHERE order_id=?", orders[i].ID)
		if err != nil {
			return nil, fmt.Errorf("error getting order: %v", err)
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (ms *MySqlStorer) DeleteOrder(ctx context.Context, id int64) error {
	err := ms.execTx(ctx, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM order_items WHERE order_id=?", id)
		if err != nil {
			return fmt.Errorf("error deleting order items: %v", err)
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM orders WHERE id=?", id)
		if err != nil {
			return fmt.Errorf("error deleting order: %v", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("error deleting order: %v", err)
	}
	return nil
}

func (ms *MySqlStorer) CreateUser(ctx context.Context, u *User) (*User, error) {
	res, err := ms.db.NamedExecContext(ctx, "INSERT INTO users (name, email, password, is_admin) VALUES (:name, :email, :password, :is_admin)", u)
	if err != nil {
		return nil, fmt.Errorf("error inserting user: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error getting last inserted id: %v", err)
	}
	u.ID = id
	return u, nil
}

func (ms *MySqlStorer) GetUser(ctx context.Context, email string) (*User, error) {
	var u User
	err := ms.db.GetContext(ctx, &u, "SELECT * FROM users WHERE email=?", email)
	if err != nil {
		return nil, fmt.Errorf("error getting user: %v", err)
	}
	return &u, nil
}

func (ms *MySqlStorer) ListUsers(ctx context.Context) ([]User, error) {
	var users []User
	err := ms.db.SelectContext(ctx, &users, "SELECT * FROM users")
	if err != nil {
		return nil, fmt.Errorf("error listing users: %v", err)
	}
	return users, nil
}

func (ms *MySqlStorer) UpdateUser(ctx context.Context, u *User) (*User, error) {
	_, err := ms.db.NamedExecContext(ctx, "UPDATE users SET name=:name, email=:email, password=:password, is_admin=:is_admin, updated_at=:updated_at WHERE id=:id", u)
	if err != nil {
		return nil, fmt.Errorf("error updating user: %v", err)
	}
	return u, nil
}

func (ms *MySqlStorer) DeleteUser(ctx context.Context, id int64) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting user: %v", err)
	}
	return nil
}

func (ms *MySqlStorer) execTx(ctx context.Context, fn func(*sqlx.Tx) error) error {
	tx, err := ms.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error starting transaction: %v", err)
	}

	err = fn(tx)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("error rolling back transaction: %v", rbErr)
		}
		return fmt.Errorf("error in transaction: %v", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

func (ms *MySqlStorer) CreateSession(ctx context.Context, s *Session) (*Session, error) {
	_, err := ms.db.NamedExecContext(ctx, "INSERT INTO sessions (id, user_email, refresh_token, is_revoked, expires_at) VALUES (:id, :user_email, :refresh_token, :is_revoked, :expires_at)", s)
	if err != nil {
		return nil, fmt.Errorf("error inserting session: %v", err)
	}
	return s, nil
}

func (ms *MySqlStorer) GetSession(ctx context.Context, id string) (*Session, error) {
	var s Session
	err := ms.db.GetContext(ctx, &s, "SELECT * FROM sessions WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("error getting session: %v", err)
	}
	return &s, nil
}

func (ms *MySqlStorer) RevokeSession(ctx context.Context, id string) error {
	_, err := ms.db.NamedExecContext(ctx, "UPDATE sessions SET is_revoked=1 WHERE id=:id", map[string]interface{}{"id": id})
	if err != nil {
		return fmt.Errorf("error revoking session: %v", err)
	}
	return nil
}

func (ms *MySqlStorer) DeleteSession(ctx context.Context, id string) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM sessions WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting session: %v", err)
	}
	return nil
}
