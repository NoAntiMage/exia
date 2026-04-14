package main

import (
	"exia/cmd"
	"exia/global"
	"exia/pkg"
)

// @title           Swagger Example API
// @version         1.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/
// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io
// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html
// @host     localhost:8000
// @BasePath  /api
func main() {
	pkg.Init()
	global.Init()

	global.STORE.Connect()
	cmd.RunService()
}
