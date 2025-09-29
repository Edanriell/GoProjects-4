package main

// Domain: E-commerce
// Subdomain: Orders (core subdomain)
// Bounded Context: Ordering

type OrderID string
type CustomerID string

type Order struct {
	ID       OrderID
	Customer CustomerID
	Items    []OrderItem
	IsPlaced bool
}

type OrderItem struct {
	ProductID string
	Quantity  int
}

func (o *Order) Place() {
	if o.IsPlaced {
		panic("order already placed")
	}
	o.IsPlaced = true
}

//	Domain
//	The domain is the sphere of knowledge and activity that your software is designed to model.
//	It’s the problem space your business cares about.
//	👉 Example:
//	If you’re building an e-commerce system, the domain is "e-commerce" (everything related to selling and buying products online).

//	Subdomain
//	A subdomain is a smaller part of the larger domain. Subdomains help break down complexity.
//	They usually fall into three categories: core, supporting, and generic.
//	👉 Example in e-commerce:
//	Core Subdomain: Product Catalog, Orders, Payments (what differentiates your business).
//	Supporting Subdomain: Customer Support, Notifications.
//	Generic Subdomain: Authentication, Logging, etc.

//	Ubiquitous Language
//	This is the shared vocabulary between developers and business experts.
//	Everyone uses the same terms to avoid misunderstandings.
//	👉 Example:
//	Business expert says: “A customer places an order.”
//	Developer writes: Order.Place(customer) instead of Order.CreateForUser(user) (because "place order" is the business term).

//	Bounded Context
//	A bounded context defines a clear boundary within which a particular domain model applies.
//	Inside a bounded context, terms have precise meanings. Between bounded contexts, the same word may mean something else.
//	👉 Example in e-commerce:
//	In the Ordering bounded context, "Order" = customer’s purchase.
//	In the Warehouse bounded context, "Order" = request to ship items.
//
//	Even though both use the word Order, they mean different things.
