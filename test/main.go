package main

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth_echo"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	}, tollbooth_echo.LimitHandler(lmt))

	e.Start(":4444")
}
