package server

import (
	"context"

	"github.com/ArturHoral/ecommerce-cart/ecomm-api/storer"
)

type Server struct {
	storer *storer.MySqlStorer
}

func NewServer(storer *storer.MySqlStorer) *Server {
	return &Server{storer: storer}
}

func (server *Server) CreateProduct(ctx context.Context, product *storer.Product) (*storer.Product, error) {
	return server.storer.CreateProduct(ctx, product)
}

func (server *Server) GetProduct(ctx context.Context, id int64) (*storer.Product, error) {
	return server.storer.GetProduct(ctx, id)
}

func (server *Server) ListProducts(ctx context.Context) ([]storer.Product, error) {
	return server.storer.ListProducts(ctx)
}

func (server *Server) UpdateProduct(ctx context.Context, product *storer.Product) (*storer.Product, error) {
	return server.storer.UpdateProduct(ctx, product)
}

func (server *Server) DeleteProduct(ctx context.Context, id int64) error {
	return server.storer.DeleteProduct(ctx, id)
}

func (server *Server) CreateOrder(ctx context.Context, order *storer.Order) (*storer.Order, error) {
	return server.storer.CreateOrder(ctx, order)
}

func (server *Server) GetOrder(ctx context.Context, id int64) (*storer.Order, error) {
	return server.storer.GetOrder(ctx, id)
}

func (server *Server) ListOrders(ctx context.Context) ([]storer.Order, error) {
	return server.storer.ListOrders(ctx)
}

func (server *Server) DeleteOrder(ctx context.Context, id int64) error {
	return server.storer.DeleteOrder(ctx, id)
}

func (server *Server) CreateUser(ctx context.Context, user *storer.User) (*storer.User, error) {
	return server.storer.CreateUser(ctx, user)
}

func (server *Server) GetUser(ctx context.Context, email string) (*storer.User, error) {
	return server.storer.GetUser(ctx, email)
}

func (server *Server) ListUsers(ctx context.Context) ([]storer.User, error) {
	return server.storer.ListUsers(ctx)
}

func (server *Server) UpdateUser(ctx context.Context, user *storer.User) (*storer.User, error) {
	return server.storer.UpdateUser(ctx, user)
}

func (server *Server) DeleteUser(ctx context.Context, id int64) error {
	return server.storer.DeleteUser(ctx, id)
}

func (server *Server) CreateSession(ctx context.Context, session *storer.Session) (*storer.Session, error) {
	return server.storer.CreateSession(ctx, session)
}

func (server *Server) GetSession(ctx context.Context, id string) (*storer.Session, error) {
	return server.storer.GetSession(ctx, id)
}

func (server *Server) RevokeSession(ctx context.Context, id string) error {
	return server.storer.RevokeSession(ctx, id)
}

func (server *Server) DeleteSession(ctx context.Context, id string) error {
	return server.storer.DeleteSession(ctx, id)
}
