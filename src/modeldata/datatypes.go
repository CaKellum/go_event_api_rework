package modeldata

import "encoding/json"

type Equipment struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (e Equipment) ToJson() ([]byte, error) {
	return json.Marshal(e)
}

type Customer struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func (c Customer) ToJson() ([]byte, error) {
	return json.Marshal(c)
}

type Employee struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func (e Employee) ToJson() ([]byte, error) {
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

func (e Event) ToJson() ([]byte, error) {
	return json.Marshal(e)
}

func FromJson[V Event | Employee | Customer | Equipment](buf []byte, t *V) error {
	return json.Unmarshal(buf, t)
}
