package main

import "errors"

type CheckoutService struct {
	shoppingCart *ShoppingCart
}

func NewCheckoutService(shoppingCart *ShoppingCart) *CheckoutService {
	return &CheckoutService{shoppingCart: shoppingCart}
}

func (c CheckoutService) AddProductToBasket(p *Product) error {
	if c.shoppingCart.IsFull {
		return errors.New("cannot add to cart, its full")
	}
	if p.CanBeBought() {
		c.shoppingCart.Products = append(c.shoppingCart.Products, *p)
		return nil
	}
	if c.shoppingCart.MaxCartSize == len(c.shoppingCart.Products) {
		c.shoppingCart.IsFull = true
	}
	return nil
}

//	We now have a central place to house domain logic that spans two entities. This will become even
//	more useful as we add more logic to CheckoutService that may use more entities (perhaps a
//	discount entity or a shipping entity). Having this logic in a single-domain service means that if other
//	clients want to implement our behavior, they can use our service, and our business invariants will be
//	automatically enforced.

//	Domain services are perfect for when we need to compose domain logic in a stateless manner. However,
//	if this doesn’t fit our use case, we likely need an application service.
