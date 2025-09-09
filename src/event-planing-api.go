package main

import (
	"encoding/json"
	"event-management/src/netops"
)

type Equipment struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (e Equipment) toJson() ([]byte, error) {
	return json.Marshal(e)
}

type Customer struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func (c Customer) toJson() ([]byte, error) {
	return json.Marshal(c)
}

type Employee struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func (e Employee) toJson() ([]byte, error) {
	return json.Marshal(e)
}

type Event struct {
	Id          string      `json:"id"`
	Name        string      `json:"name"`
	Address     string      `json:"address"`
	StartTime   string      `json:"start_time"`
	EndTime     string      `json:"end_time"`
	Equipment   []Equipment `json:"equipment"`
	Price       float64     `json:"price"`
	Employees   []Employee  `json:"employees"`
	OnsiteMGR   Employee    `json:"onsite_manager"`
	CustomerPOC Customer    `json:"customer_point_of_contact"`
}

func (e Event) toJson() ([]byte, error) {
	return json.Marshal(e)
}

func FromJson[V Event | Employee | Customer | Equipment](buf []byte, t *V) error {
	return json.Unmarshal(buf, t)
}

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

func parseEndpoint(req netops.Request) netops.Response {
	emp := Employee{"abc123", "jon doe", "email@emailService.email", "(123)456-7890"}
	custer := Customer{"abc123", "jane doe", "email@emailService.email", "(012)345-6789"}
	var data []byte
	var err error
	switch req.Path {
	case employee:
		switch req.Method {
		case netops.GET:
			if data, err = emp.toJson(); err != nil {
				return InternalErrorReturn()
			}
			return SuccessReturn(data)
		}
		MethodNotAllowedErrorReturn()
	case employees:
		switch req.Method {
		case netops.GET:
			empList := []Employee{emp}
			if data, err = json.Marshal(empList); err != nil {
				return InternalErrorReturn()
			}
			return SuccessReturn(data)
		}
		MethodNotAllowedErrorReturn()
	case customer:
		switch req.Method {
		case netops.GET:
			if data, err = custer.toJson(); err != nil {
				return InternalErrorReturn()
			}
			return SuccessReturn(data)
		}
		MethodNotAllowedErrorReturn()
	case customers:
		switch req.Method {
		case netops.GET:
			customerList := []Customer{custer}
			if data, err = json.Marshal(customerList); err != nil {
				return InternalErrorReturn()
			}
			return SuccessReturn(data)
		}
		MethodNotAllowedErrorReturn()
	case event:
		switch req.Method {
		}
		MethodNotAllowedErrorReturn()
	case events:
		switch req.Method {
		}
		MethodNotAllowedErrorReturn()
	case equipment:
		switch req.Method {
		}
		MethodNotAllowedErrorReturn()
	case equipments:
		switch req.Method {
		}
		MethodNotAllowedErrorReturn()
	}
	return netops.Response{Body: make([]byte, 0), HttpCode: 404, Msg: "resource not found"}
}

func SuccessReturn(data []byte) netops.Response {
	return netops.Response{Body: data, HttpCode: 200, Msg: "ok"}
}

func MethodNotAllowedErrorReturn() netops.Response {
	return netops.Response{Body: make([]byte, 0), HttpCode: 405, Msg: "Method Not Allowed"}
}

func InternalErrorReturn() netops.Response {
	return netops.Response{Body: make([]byte, 0), HttpCode: 500, Msg: "Internal server error"}
}

var endpointMap map[string][]netops.MethodHTTP = map[string][]netops.MethodHTTP{
	employee: []netops.MethodHTTP{netops.GET, netops.POST},
}

func main() {
	netops.StartServer(parseEndpoint)
}
