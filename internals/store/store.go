package store

import (
	"database/sql"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/Parachurami/types"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		db: db,
	}
}

func (s *Store) SubmitQuestion(question *types.SubmitQuestionParams) error {
	_, sqlErr := sq.Insert("answers").Columns("content", "recipient", "createdAt").Values(question.Content, question.Recipient, time.Now()).RunWith(s.db).Exec()
	if sqlErr != nil {
		return sqlErr
	}
	return nil
}

func (s *Store) GetQuestions() ([]types.Question, error) {
	rows, queryErr := sq.Select("content", "createdAt", "recipient").From("answers").RunWith(s.db).Query()
	if queryErr != nil {
		return nil, queryErr
	}
	questions := make([]types.Question, 0)
	for rows.Next() {
		question := new(types.Question)
		if err := rows.Scan(&question.Content, &question.CreatedAt, &question.Recipient); err != nil {
			return nil, err
		}
		questions = append(questions, *question)
	}
	return questions, nil
}
