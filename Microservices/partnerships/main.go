package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type Res struct {
	AvailableHotels []struct {
		Name               string `json:"name"`
		PriceInUSDPerNight int    `json:"priceInUSDPerNight"`
	} `json:"availableHotels"`
}

func main() {
	rand.Seed(time.Now().UnixNano())
	min := 1
	max := 10

	sampleRes := Res{AvailableHotels: []struct {
		Name               string `json:"name"`
		PriceInUSDPerNight int    `json:"priceInUSDPerNight"`
	}{
		{
			Name:               "some hotel",
			PriceInUSDPerNight: 300,
		},
		{
			Name:               "some other hotel",
			PriceInUSDPerNight: 30,
		},
		{
			Name:               "some third hotel",
			PriceInUSDPerNight: 90,
		},
		{
			Name:               "some fourth hotel",
			PriceInUSDPerNight: 80,
		},
	}}

	b, err := json.Marshal(sampleRes)
	if err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()
	r.
		Path("/partnerships").
		HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			ran := rand.Intn(max - min + 1)
			if ran > 7 {
				writer.WriteHeader(http.StatusInternalServerError)
				return
			}
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write(b)
		})

	log.Println("running")
	if err := http.ListenAndServe(":3031", r); err != nil {
		log.Fatal(err)
	}
}

//	Microservices, or microservice architecture, is a pattern of software development where teams build
//	small services, with their own databases that communicate by some form of Remote Procedure Call
//	(RPC). Microservices are as much an organizational decision as they are a technical one; the goal is
//	to make it as simple as possible to scale both teams and software.

//	Microservices typically exhibit the following characteristics:
//	• The service can be developed, deployed, and scaled independently; it should not impact the
//	function of other services. It does not share code with other services, and communication with
//	other services happens over some form of RPC.
//	• The service does not depend on other services being available to be successful. This does not
//	necessarily mean it can do 100% of its function without another service being available, but it
//	does mean another service crashing should not lead to our service crashing.
//	• The service solves a specific problem and solves it well. As the system grows more capabilities,
//	it might be reconsidered to be broken into smaller microservices.

//	The following are some of the key benefits of microservices:
//	• Microservices enable teams to move fast. Teams work and act within a small well-defined
//	context and are empowered to make decisions themselves. This means the software development
//	life cycle can be completed much quicker.
//	• Flexible scaling. Services can be scaled for their specific needs rather than just having one
//	global configuration.
//	• Easier deployments. Since the code base is smaller and more focused, it is easier to build a
//	deployment approach that suits your needs. Because it’s faster, it also encourages and enables
//	more experimentation as changes can be easily tested and rolled back.
//	• Freedom to explore different technologies. Using a different programming language or
//	database is no problem in a microservice architecture.
//	• More resilient. Patterns can be adopted to ensure most of our architecture is available even
//	when others are facing problems. We will explore this more in this chapter.

//	The following are the key drawbacks:
//	• Distributed systems require more expertise to manage than a monolithic architecture. Without
//	much better visibility and tooling, you may see errors and issues that can appear “random”.
//	• Engineers need to have a wider skillset than those who work on monolithic architectures. They
//	may need to become familiar with platforms such as Kubernetes, and they need to think and
//	care more about latency and networking.
//	• Testing user journeys can be much harder, especially in event-driven systems.
