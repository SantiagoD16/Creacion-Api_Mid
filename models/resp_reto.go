package models

type PeticionReto struct {
	Tabla1 string `json:"tabla1"`
	Tabla2 struct {
		Nombre string `json:"nombre"`
		Start  string `json:"start"`
	} `json:"tabla2"`
}

type ResponseMID struct {
	Tabla1 interface{} `json:"TABLA1"`
	Tabla2 interface{} `json:"TABLA2"`
}

type CrudResponse struct {
	Success bool        `json:"Success"`
	Status  string      `json:"Status"`
	Message string      `json:"Message"`
	Data    interface{} `json:"Data"`
}
