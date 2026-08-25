package main

import "github.com/fantasticmao/nginx-log-analyzer/handler"

type outputHandler struct {
	handler.Handler
}

func newOutputHandler(h handler.Handler) handler.Handler {
	return &outputHandler{h}
}

func (h *outputHandler) Output(limit int) {
	if !jsonOutput {
		h.Handler.Output(limit)
		return
	}

	if jsonHandler, ok := h.Handler.(interface{ OutputJSON(limit int) }); ok {
		jsonHandler.OutputJSON(limit)
		return
	}

	h.Handler.Output(limit)
}
