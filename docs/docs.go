

package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "schemes": ["http"],
    "swagger": "2.0",
    "info": {
        "description": "API сервис для управления подписками пользователей",
        "title": "Subscription Service API",
        "version": "1.0"
    },
    "host": "localhost:8080",
    "basePath": "/"
}`

type swaggerInfo struct {
	Version     string
	Host        string
	BasePath    string
	Schemes     []string
	Title       string
	Description string
}

var SwaggerInfo swaggerInfo


func (s *swaggerInfo) ReadDoc() string {
	return docTemplate
}

func init() {
	swag.Register(swag.Name, &swaggerInfo{
		Version:     "1.0",
		Host:        "localhost:8080",
		BasePath:    "/",
		Schemes:     []string{"http"},
		Title:       "Subscription Service API",
		Description: "API сервис для управления подписками пользователей",
	})
}
