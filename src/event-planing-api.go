package main

import (
	"event-management/src/endpoints"
	"event-management/src/netops"
)

// ENDPOINTPATHS
const (
	employees  string = "/employee"
	employee   string = "/employee/id"
	customers  string = "/customer"
	customer   string = "/customer/id"
	events     string = "/event"
	event      string = "/event/id"
	equipments string = "/equipment"
	equipment  string = "/equipment/id"
)

func main() {
	endpoints.RegisterGetEndpoints()
	netops.StartServer()
}
