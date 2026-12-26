## tollbooth_echo

[Echo](https://github.com/labstack/echo) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9, Echo v4 and Go 1.25 or newer.

## Five Minutes Tutorial

```go
package main

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_echo"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, world!")
	}, tollbooth_echo.LimitHandler(lmt))

	e.Start(":4444")
}
```

To try it, run the example server in one terminal:

```bash
cd test
go run main.go
```

and send a few requests from another terminal:

```bash
./scripts/test.sh
```
