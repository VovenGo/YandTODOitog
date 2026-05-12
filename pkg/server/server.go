package server

import (
	"net/http"

	"YandTODO/pkg/api"
)

const (
	webDir = "web"
)

func Run(port string, password string) error {
	api.Init(password)
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	return http.ListenAndServe(":"+port, nil)
}
