package main

//	Domain services are stateless operations within a domain that complete a certain activity. Sometimes,
//	we will come across processes we cannot find a good way to model in an entity or value object; in
//	these cases, it’s a good idea to use a domain service.

//	It is particularly tricky to outline rules to use domain services; however, some things that you should
//	look out for are the following:
//	• The code you are about to write performs a significant piece of business logic within one domain
//	• You are transforming one domain object into another
//	• You are taking the properties of two or more domain objects to calculate a value

//	Services should always be expressed using ubiquitous language from within the bounded context,
//	just like everything else we do in DDD.

type Product struct {
	ID             int
	InStock        bool
	InSomeonesCart bool
}

func (p *Product) CanBeBought() bool {
	return p.InStock && !p.InSomeonesCart
}

type ShoppingCart struct {
	ID          int
	Products    []Product
	IsFull      bool
	MaxCartSize int
}

func (s *ShoppingCart) AddToCart(p Product) bool {
	if s.IsFull {
		return false
	}
	if p.CanBeBought() {
		s.Products = append(s.Products, p)
		return true
	}
	if s.MaxCartSize == len(s.Products) {
		s.IsFull = true
	}
	return true
}

//	The code looks reasonable at first, but it is problematic. While implementing ShoppingCart, we
//	referenced another entity and added business logic, which does not really belong to ShoppingCart.
//	To avoid this issue, we move the logic to a domain service
