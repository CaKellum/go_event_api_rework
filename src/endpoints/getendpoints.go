package endpoints

import (
	"encoding/json"
	"event-management/src/modeldata"
	"event-management/src/netops"
)

func getAllEmployees(req netops.Request) netops.Response {
	emp := []modeldata.Employee{{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}}
	var body []byte
	var err error
	if body, err = json.Marshal(emp); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getEmployeeById(req netops.Request) netops.Response {
	emp := modeldata.Employee{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}
	var body []byte
	var err error
	if body, err = emp.ToJson(); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getAllCustomers(req netops.Request) netops.Response {
	emp := []modeldata.Customer{{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}}
	var body []byte
	var err error
	if body, err = json.Marshal(emp); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getCustomerById(req netops.Request) netops.Response {
	emp := modeldata.Customer{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}
	var body []byte
	var err error
	if body, err = emp.ToJson(); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getAllEquipment(req netops.Request) netops.Response {
	equip := []modeldata.Equipment{{Name: "table", Id: "table1", Description: "it is the only table we have"}}
	var body []byte
	var err error
	if body, err = json.Marshal(equip); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getEquipmentById(req netops.Request) netops.Response {
	equip := modeldata.Equipment{Name: "table", Id: "table1", Description: "it is the only table we have"}
	var body []byte
	var err error
	if body, err = equip.ToJson(); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getAllEvents(req netops.Request) netops.Response {
	event := []modeldata.Event{{
		Id:          "event1",
		Name:        "manson house party",
		Address:     "1234 Seaseme St, Brooklyn, NY",
		StartTime:   "2025-12-12T20:00:00Z0:00",
		EndTime:     "2025-12-12T23:00:00Z0:00",
		Equipment:   []modeldata.Equipment{{Name: "table", Id: "table1", Description: "it is the only table we have"}},
		Price:       5000.00,
		Employees:   []modeldata.Employee{{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}},
		OnsiteMGR:   modeldata.Employee{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"},
		CustomerPOC: modeldata.Customer{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"},
	}}
	var body []byte
	var err error
	if body, err = json.Marshal(event); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func getEventById(req netops.Request) netops.Response {
	event := modeldata.Event{
		Id:          "event1",
		Name:        "manson house party",
		Address:     "1234 Seaseme St, Brooklyn, NY",
		StartTime:   "2025-12-12T20:00:00Z0:00",
		EndTime:     "2025-12-12T23:00:00Z0:00",
		Equipment:   []modeldata.Equipment{{Name: "table", Id: "table1", Description: "it is the only table we have"}},
		Price:       5000.00,
		Employees:   []modeldata.Employee{{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"}},
		OnsiteMGR:   modeldata.Employee{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"},
		CustomerPOC: modeldata.Customer{Id: "abcd1234", Name: "John doe", Email: "email@email.com", Phone: "(123)456-7890"},
	}
	var body []byte
	var err error
	if body, err = event.ToJson(); err != nil {
		return netops.InternalError()
	}
	return netops.Success(body)
}

func RegisterGetEndpoints() {
	netops.RegisterEndpoint(netops.GET, "/employee/all", getAllEmployees)
	netops.RegisterEndpoint(netops.GET, "/employee/id", getEmployeeById)
	netops.RegisterEndpoint(netops.GET, "/customer/all", getAllCustomers)
	netops.RegisterEndpoint(netops.GET, "/customer/id", getCustomerById)
	netops.RegisterEndpoint(netops.GET, "/equipment/all", getAllEquipment)
	netops.RegisterEndpoint(netops.GET, "/equipment/id", getEquipmentById)
	netops.RegisterEndpoint(netops.GET, "/event/all", getAllEvents)
	netops.RegisterEndpoint(netops.GET, "/event/id", getEventById)
}
