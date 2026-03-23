package db

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

const createTable = `
CREATE TABLE IF NOT EXISTS repo_scores (
	id            SERIAL PRIMARY KEY,
	name          TEXT NOT NULL,
	score         INTEGER NOT NULL,
	details_json  JSONB NOT NULL DEFAULT '{}',
	validated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	UNIQUE(name, validated_at)
);
CREATE INDEX IF NOT EXISTS idx_repo_scores_name ON repo_scores(name);
CREATE INDEX IF NOT EXISTS idx_repo_scores_score ON repo_scores(score);
`

type ScoreRow struct {
	Name        string    `json:"name"`
	Score       int       `json:"score"`
	DetailsJSON string    `json:"details_json"`
	ValidatedAt time.Time `json:"validated_at"`
}

type Store struct {
	db *sql.DB
}

func New(connStr string) (*Store, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(createTable); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) SaveScore(ctx context.Context, name string, score int, detailsJSON string, validatedAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO repo_scores (name, score, details_json, validated_at)
		 VALUES ($1, $2, $3::jsonb, $4)
		 ON CONFLICT (name, validated_at) DO UPDATE SET score = $2, details_json = $3::jsonb`,
		name, score, detailsJSON, validatedAt,
	)
	return err
}

func (s *Store) ListScores(ctx context.Context) ([]ScoreRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ON (name) name, score, details_json, validated_at
		FROM repo_scores
		ORDER BY name, validated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ScoreRow
	for rows.Next() {
		var r ScoreRow
		if err := rows.Scan(&r.Name, &r.Score, &r.DetailsJSON, &r.ValidatedAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *Store) GetScore(ctx context.Context, repo string) (*ScoreRow, error) {
	var r ScoreRow
	err := s.db.QueryRowContext(ctx, `
		SELECT name, score, details_json, validated_at
		FROM repo_scores
		WHERE name = $1
		ORDER BY validated_at DESC
		LIMIT 1
	`, repo).Scan(&r.Name, &r.Score, &r.DetailsJSON, &r.ValidatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}
