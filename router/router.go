package router

import (
	"fmt"
	"log/slog"

	"github.com/codecrafters-io/http-server-starter-go/handlers"
)

type Router map[[2]string]func(request handlers.Request, response handlers.Response)

func Constructor() Router {
	return Router{}
}

func (r *Router) Register(method string, path string, fn func(request handlers.Request, response handlers.Response)) {
	key := [2]string{method, path}
	if _, ok := (*r)[key]; ok {
		err := fmt.Errorf("method %s already registered for path %s", method, path)
		slog.Error("Error trying to insert a new method: ", "error", err)
		return
	}

	(*r)[key] = fn
}
