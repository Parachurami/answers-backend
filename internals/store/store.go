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
