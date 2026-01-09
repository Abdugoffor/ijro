package tracksolidpro_cmd

import (
	tracksolidpro_handler "ijro-nazorat/modul/tracksolidpro/handler"
	"log"

	"github.com/labstack/echo/v4"
)

func Cmd(route *echo.Echo, log *log.Logger) {
	routerGroup := route.Group("/admin/tracksolidpro")
	{
		tracksolidpro_handler.NewHandler(routerGroup, log)
	}
}
