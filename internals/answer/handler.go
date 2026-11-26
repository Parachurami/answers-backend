package answer

import (
	"encoding/json"
	"net/http"

	"github.com/Parachurami/types"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) SubmitQuestion(res http.ResponseWriter, req *http.Request) {
	var params types.SubmitQuestionParams
	if req.Body == nil || req.ContentLength < 1 {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(400)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  400,
			"message": "Body cannot be empty",
		})
		return
	}
	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	decoder.Decode(&params)
	if err := h.service.AddQuestion(&params); err != nil {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(400)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  400,
			"message": err.Error(),
		})
		return
	}
	res.Header().Set("content-type", "application/json")
	res.WriteHeader(200)
	json.NewEncoder(res).Encode(map[string]any{
		"status":  200,
		"message": "Sucessfully Added",
	})

}

func (h *handler) GetQuestions(res http.ResponseWriter, req *http.Request) {
	data, err := h.service.GetQuestions()
	if err != nil {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(500)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  500,
			"message": "Internal Server Error",
		})
		return
	}

	res.Header().Set("content-type", "application/json")
	res.WriteHeader(200)
	json.NewEncoder(res).Encode(map[string]any{
		"status":  200,
		"message": "Success",
		"data":    data,
	})

}
