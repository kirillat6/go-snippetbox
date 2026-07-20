package models

import (
	"database/sql"
	"errors"
	"time"
)

type Snippet struct {
	ID        int
	Title     string
	Content   string
	CreatedAt time.Time
	Expires   time.Time
}

type SnippetModel struct {
	DB *sql.DB
}

func (m *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	stmt := `INSERT INTO snippets (title, content, createdAt, expires)
	VALUES($1, $2, NOW(), NOW() + $3 * INTERVAL '1 day') RETURNING id`

	var lastId int

	err := m.DB.QueryRow(stmt, title, content, expires).Scan(&lastId)
	if err != nil {
		return 0, err
	}

	return int(lastId), nil
}

func (m *SnippetModel) Get(id int) (Snippet, error) {
	stmt := `SELECT id, title, content, createdAt, expires FROM snippets 
	WHERE expires > NOW() AT TIME ZONE 'UTC' AND id = $1`

	row := m.DB.QueryRow(stmt, id)
	
	var s Snippet

	err := row.Scan(&s.ID, &s.Title, &s.Content, &s.CreatedAt, &s.Expires)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Snippet{}, ErrNoRecord
		} else {
			return Snippet{}, err
		}
	}

	return s, nil
}

func (m *SnippetModel) Latest() ([]Snippet, error) {
	return nil, nil
}