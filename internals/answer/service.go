package answer

import (
	"errors"
	"log"

	"github.com/Parachurami/internals/store"
	"github.com/Parachurami/types"
)

type Service interface {
	AddQuestion(*types.SubmitQuestionParams) error
	GetQuestions() ([]types.Question, error)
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

func (s *svc) GetQuestions() ([]types.Question, error) {
	data, err := s.store.GetQuestions()
	if err != nil {
		log.Printf("Could not get questions in the questions service: %v\n", err.Error())
		return nil, errors.New("Could not get questions")
	}
	return data, nil
}
