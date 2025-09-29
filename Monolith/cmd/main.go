package main

import (
	"context"
	"log"

	"github.com/Rhymond/go-money"
	"github.com/google/uuid"

	coffeeco "coffeeco/internal"
	"coffeeco/internal/payment"
	"coffeeco/internal/purchase"
	"coffeeco/internal/store"
)

func main() {

	ctx := context.Background()

	// This is the test key from Stripe's documentation.
	stripeTestAPIKey := "sk_test_4eC39HqLyjWDarjtT1zdp7dc"

	// This is a test token from Stripe's documentation.
	cardToken := "tok_visa"

	// This is the credentials for mongo.
	mongoConString := "mongodb://root:example@localhost:27017"
	csvc, err := payment.NewStripeService(stripeTestAPIKey)
	if err != nil {
		log.Fatal(err)
	}

	prepo, err := purchase.NewMongoRepo(ctx, mongoConString)
	if err != nil {
		log.Fatal(err)
	}
	if err := prepo.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	sRepo, err := store.NewMongoRepo(ctx, mongoConString)
	if err != nil {
		log.Fatal(err)
	}
	if err := sRepo.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	sSvc := store.NewService(sRepo)

	svc := purchase.NewService(csvc, prepo, sSvc)

	someStoreID := uuid.New()

	pur := &purchase.Purchase{
		CardToken: &cardToken,
		Store: store.Store{
			ID: someStoreID,
		},
		ProductsToPurchase: []coffeeco.Product{{
			ItemName:  "item1",
			BasePrice: *money.New(3300, "USD"),
		}},
		PaymentMeans: payment.MEANS_CARD,
	}
	if err := svc.CompletePurchase(ctx, someStoreID, pur, nil); err != nil {
		log.Fatal(err)
	}

	log.Println("purchase was successful")
}

//	A monolithic application, or monolith, is likely a term you have heard before, as it is probably the
//	most popular pattern for developing an enterprise application. We call it a monolithic application
//	if all the different components of the system are encapsulated into a single unit – for example, if the
//	user interface, several domains, and infrastructure services are combined into a single deployable
//	unit.

//	Monolithic applications remain popular because of the following reasons:
//	• They are simple to develop. All code and concerns exist in a single place, and you do not need
//	to worry as much about the failures that can come with remote procedure calls in distributed
//	systems
//	• They are simple to deploy. There is only one deployable, and its requirements should be
//	well understood.
//	• They are simple to scale (to a point). Need more power? Simply deploy more versions of the
//	application behind a load balancer.
//	However, there are also some major downsides. These downsides tend to appear as the application
//	grows in complexity and/or scale:
//	• The startup time for the application can become multiple minutes. This quickly adds up to
//	many hours wasted by engineers during development.
//	• Scaling the application starts to become difficult. In addition to the slow startup time, which
//	can impact customers, monoliths can only typically scale in one dimension. And since the
//	application covers so many different use cases, a lot of time can be spent optimizing configuration
//	to cover all these use cases. This can lead to monoliths becoming very expensive on a resource
//	front (for example, CPUs).
//	• Continuous deployment becomes slow. Even if you make a small code change to a specific part,
//	you must deploy the entire application. This gets slower and slower as the application grows in
//	complexity. Deployments taking longer than an hour are not unheard of.
//	• A long-term commitment to a specific technology stack is necessary. If your monolithic application
//	is written in PHP, you must continue to use PHP, even if new application requirements would
//	be better suited for new technology, or if you hire an expert in a different language – you have
//	to stick with PHP. Moving to a new language would require a rewrite of the entire system
//	(or parts of it if you decide to move to microservices.
//	• Changes become difficult to make. With the pressure of delivery and the barrier to beginning
//	development getting higher, oftentimes, the modularity of the system can become blurred.
//	This is where DDD can help!
