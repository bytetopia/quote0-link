package server

import (
	"errors"
	"net/http"

	"github.com/bytetopia/quote0-link/app/internal/autostart"
)

func (service *Service) getSettings(writer http.ResponseWriter, _ *http.Request) {
	enabled, err := autostart.Enabled()
	if err != nil {
		fail(writer, http.StatusInternalServerError, err)
		return
	}
	respond(writer, http.StatusOK, map[string]any{"autostart": enabled})
}

func (service *Service) setAutostart(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decode(writer, request, 1024, &input); err != nil || input.Enabled == nil {
		fail(writer, http.StatusBadRequest, errors.New("expected an enabled boolean"))
		return
	}
	service.configMu.Lock()
	defer service.configMu.Unlock()
	if err := autostart.Set(service.executable, *input.Enabled); err != nil {
		fail(writer, http.StatusInternalServerError, err)
		return
	}
	respond(writer, http.StatusOK, map[string]any{"autostart": *input.Enabled})
}
