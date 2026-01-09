package main

import (
	"ijro-nazorat/config"
	"ijro-nazorat/helper"
	category_cmd "ijro-nazorat/modul/category"
	tracksolidpro_cmd "ijro-nazorat/modul/tracksolidpro/cmd"
	"ijro-nazorat/seeder"
	"log"

	"github.com/labstack/echo/v4"
)

func main() {
	helper.LoadEnv()
	config.DBConnect()
	seeder.DBSeeders()

	route := echo.New()

	route.Validator = config.NewValidator()

	category_cmd.Cmd(route, config.DB, log.Default())
	tracksolidpro_cmd.Cmd(route, log.Default())

	route.Logger.Fatal(route.Start(":" + helper.ENV("HTTP_PORT")))
}
