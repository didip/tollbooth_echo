// Package tollbooth_echo provides rate-limiting middleware for Echo.
package tollbooth_echo

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/labstack/echo/v4"
)

// LimitMiddleware returns Echo middleware that rate-limits requests with lmt.
func LimitMiddleware(lmt *limiter.Limiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			httpError := tollbooth.LimitByRequest(lmt, c.Response(), c.Request())
			if httpError == nil {
				return next(c)
			}

			lmt.ExecOnLimitReached(c.Response(), c.Request())
			if lmt.GetOverrideDefaultResponseWriter() {
				return nil
			}
			return c.Blob(httpError.StatusCode, lmt.GetMessageContentType(), []byte(httpError.Message))
		}
	}
}

// LimitHandler is the same as LimitMiddleware.
func LimitHandler(lmt *limiter.Limiter) echo.MiddlewareFunc {
	return LimitMiddleware(lmt)
}
