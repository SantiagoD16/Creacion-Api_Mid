package controllers

import (
	"encoding/json"

	"github.com/SantiagoD16/test_api_mid/helpers"
	"github.com/SantiagoD16/test_api_mid/models"
	_ "github.com/SantiagoD16/test_api_mid/models"
	"github.com/astaxie/beego"
	"github.com/udistrital/utils_oas/customerrorv2"
	_ "github.com/udistrital/utils_oas/errorhandler"
	"github.com/udistrital/utils_oas/requestresponse"
)

type RetoController struct {
	beego.Controller
}

func (c *RetoController) URLMapping() {
	c.Mapping("Post", c.Post)
}

// Post ...
// @Title Post
// @Description create RetoControl
// @Param	body		body 	models.RespReto	true		"body for RetoControl content"
// @Success 201 {int} models.RespReto
// @Failure 403 body is empty
// @router / [post]
func (c *RetoController) Post() {
	defer beego.ErrorController(&customerrorv2.CustomErrorController{})

	var body models.PeticionReto
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &body); err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = requestresponse.APIResponseDTO(false, 400, nil, "JSON inválido")
		c.ServeJSON()
		return
	}

	resultado, err := helpers.ProcesarReto(body)

	if err == nil {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = requestresponse.APIResponseDTO(true, 200, resultado)
	} else {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = requestresponse.APIResponseDTO(false, 400, nil, err.Error())
	}

	c.ServeJSON()
}
