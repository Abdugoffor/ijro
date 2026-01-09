package tracksolidpro_handler

import (
	tracksolidpro_service "ijro-nazorat/modul/tracksolidpro/service"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

type handler struct {
	log    *log.Logger
	client *tracksolidpro_service.Client
}

func NewHandler(g *echo.Group, log *log.Logger) {
	h := &handler{
		log:    log,
		client: tracksolidpro_service.NewClient(),
	}

	g.GET("/devices", h.GetDevices)
	g.GET("/location/:imei", h.GetLocation)
}

func (h *handler) GetDevices(ctx echo.Context) error {
	data, err := h.client.GetDevices()
	{
		if err != nil {
			return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}
	return ctx.JSON(http.StatusOK, data)
}

func (h *handler) GetLocation(ctx echo.Context) error {
	imei := ctx.Param("imei")
	data, err := h.client.GetLocation(imei)
	{
		if err != nil {
			return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}
	return ctx.JSON(http.StatusOK, data)
}
