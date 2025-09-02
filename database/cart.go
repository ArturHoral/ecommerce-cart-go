package database

import "errors"

var (
	ErrCantFindProduct    = errors.New("can't find product")
	ErrCantDecodeProduct  = errors.New("can't decode product")
	ErrUserIdIsNotValid   = errors.New("this user is not valid")
	ErrCantUpdateCartItem = errors.New("can't add this product to cart")
	ErrCantRemoveItemCart = errors.New("can't remove item from cart")
	ErrCantGetItem        = errors.New("was unable to get item")
	ErrCantBuyCartItem    = errors.New("can't buy cart item")
)

func AddProductToCart() {

}

func RemoveCartItem() {

}

func BuyItemFromCart() {

}

func InstantBuyer() {

}
