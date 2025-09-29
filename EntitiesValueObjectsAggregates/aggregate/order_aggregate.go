package main

import "errors"

// Aggregate Root
type Order struct {
	ID       string
	Customer string
	items    []OrderItem
	isPlaced bool
}

// Entity inside the aggregate
type OrderItem struct {
	ProductID string
	Quantity  int
}

// Method exposed on aggregate root
func (o *Order) AddItem(productID string, quantity int) error {
	if o.isPlaced {
		return errors.New("cannot add items to a placed order")
	}
	o.items = append(o.items, OrderItem{ProductID: productID, Quantity: quantity})
	return nil
}

// Method exposed on aggregate root
func (o *Order) Place() error {
	if len(o.items) == 0 {
		return errors.New("cannot place empty order")
	}
	o.isPlaced = true
	return nil
}

//	An aggregate is a cluster of domain objects (entities + value objects) that are treated as a single unit for data changes.
//	It defines consistency boundaries:
//	Everything inside the aggregate is consistent after each transaction.
//	You only modify aggregates through their root.

//	Aggregate Root
//	The aggregate root is the main entity that:
//	Guarantees consistency of the whole aggregate.
//	Is the only entry point to modify other entities inside the aggregate.
//	Has a global identity (accessible outside).
//	👉 Other entities inside the aggregate may have identity, but they are only accessible through the root.

//	Aggregate: Order (contains OrderItems).
//	Aggregate Root: Order.
//	OrderItem is not an aggregate root (it cannot exist without an Order).

//	🧩 Analogy
//	Think of an aggregate as a tree 🌳:
//	The root is the only part you can grab to move the tree.
//	Branches (entities) and leaves (value objects) belong to the tree but cannot exist independently.

//	Aggregate = cluster of entities + value objects treated as a unit.
//	Aggregate Root = main entity that enforces invariants and acts as the only entry point.
//	Example:
//	Order (aggregate root)
//	OrderItems (entities inside)
//	Money (could be a value object inside aggregate).

//	Order → the aggregate root
//	OrderItem → just an entity inside the Order aggregate

//	❌ Common misunderstanding
//	OrderItem is not its own aggregate here.
//	It doesn’t have a lifecycle outside of Order.
//	You cannot load, save, or update an OrderItem independently.
//	All access to OrderItem happens through the Order root (e.g., via AddItem).

//	✅ If OrderItem were its own aggregate
//	That would mean:
//	It has its own repository (OrderItemRepository).
//	It can be created/modified independently of Order.
//	It has its own aggregate root identity (OrderItemID).

//	💡 Rule of thumb
//	If an object cannot exist without its parent → it’s just an entity inside the aggregate.
//	If an object has its own independent lifecycle and repository → it’s an aggregate root.

//	Will Product be an aggregate?
//	Most likely, yes.
//	Product usually has its own lifecycle, rules, and repository.

//	Example:
//	You create products in the Catalog subdomain.
//	You update product descriptions, prices, stock, etc. independently.
//	Orders only need to know the product’s ID (and maybe snapshot values like price at order time).

//	So:
//	Product = its own aggregate root in the Catalog bounded context.
//	Order = its own aggregate root in the Ordering bounded context.
//	👉 The two aggregates reference each other only by ID, not by direct object navigation.
