package controller

import (
	"calendar/internal"
	"fmt"
	"net/http"
)

type Server struct {
	Server  *http.Server
	usecase UsecaseInterface
	logger  internal.LoggerInterface
}

func New(host string, port int, u UsecaseInterface, l internal.LoggerInterface) *Server {

	s := &Server{
		Server: &http.Server{
			Addr: fmt.Sprintf("%s:%d", host, port),
		},
		usecase: u,
	}
	s.SetupRouter()
	return s

}
