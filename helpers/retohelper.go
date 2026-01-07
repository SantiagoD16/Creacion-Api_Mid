package helpers

import (
	"fmt"

	"github.com/SantiagoD16/test_api_mid/models"
)

func ProcesarReto(body models.PeticionReto) (map[string]interface{}, error) {

	var crudTabla1 models.CrudResponse
	url1 := "http://localhost:8080/v1/" + body.Tabla1

	status, err := getJsonTest(url1, &crudTabla1)
	if err != nil || status != 200 {
		return nil, fmt.Errorf("error consultando tabla1")
	}
	fmt.Println(url1)
	var crudTabla2 models.CrudResponse

	url2 := fmt.Sprintf(
		"http://localhost:8080/v1/%s/?query=Nombre__startswith:%s",
		body.Tabla2.Nombre,
		body.Tabla2.Start,
	)
	fmt.Println(url2)
	status, err = getJsonTest(url2, &crudTabla2)
	if err != nil || status != 200 {
		return nil, fmt.Errorf("error consultando tabla2")
	}

	data2, _ := crudTabla2.Data.([]interface{})

	resp := map[string]interface{}{
		"TABLA1": crudTabla1.Data,
		"TABLA2": data2,
	}

	return resp, nil
}
