package httptransport

import (
	"github.com/labstack/echo/v4"

	"main_queue/gen/serverhttp"
)

// NewServer configures an Echo server, registers routes, and returns it ready to start.
func NewServer(h serverhttp.ServerInterface) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	serverhttp.RegisterHandlersWithBaseURL(e, h, "/api")

	return e
}
