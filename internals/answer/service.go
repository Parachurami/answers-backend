package answer

import (
	"errors"
	"log"

	"github.com/Parachurami/internals/store"
	"github.com/Parachurami/types"
)

type Service interface {
	AddQuestion(*types.SubmitQuestionParams) error
}

type svc struct {
	store *store.Store
}

func NewService(store *store.Store) Service {
	return &svc{
		store: store,
	}
}

func (s *svc) AddQuestion(params *types.SubmitQuestionParams) error {
	if params.Content == "" {
		return errors.New("Content cannot be empty")
	}
	if err := s.store.SubmitQuestion(params); err != nil {
		log.Printf("Err inserting answer in the service: %v", err.Error())
		return errors.New("Error submitting answer")
	}
	return nil
}
