package storage

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
)

type DB struct {
	conn *sql.DB
}

type CurationAudit struct {
	ID               uuid.UUID        `json:"id"`
	ArticleURL       string           `json:"article_url"`
	Recommendation   string           `json:"recommendation"`
	Reasoning        string           `json:"reasoning"`
	Summary          string           `json:"summary"`
	CuratedAt        time.Time        `json:"curated_at"`
	PromptVersion    string           `json:"prompt_version"`
	ModelName        string           `json:"model_name"`
	MinifluxEntryID  *int64           `json:"miniflux_entry_id,omitempty"`
	ArticleTitle     *string          `json:"article_title,omitempty"`
	ArticleContent   *string          `json:"article_content,omitempty"`
	ContentEmbedding *pgvector.Vector `json:"content_embedding,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

func NewDB(databaseURL string) (*DB, error) {
	conn, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) SaveCurationAudit(audit CurationAudit) error {
	query := `
		INSERT INTO curation_audits (
			id, article_url, recommendation, reasoning, summary, curated_at, 
			prompt_version, model_name, miniflux_entry_id, article_title, 
			article_content, content_embedding, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)`

	now := time.Now()
	if audit.ID == uuid.Nil {
		audit.ID = uuid.New()
	}
	if audit.CreatedAt.IsZero() {
		audit.CreatedAt = now
	}
	if audit.UpdatedAt.IsZero() {
		audit.UpdatedAt = now
	}

	_, err := db.conn.Exec(query,
		audit.ID,
		audit.ArticleURL,
		audit.Recommendation,
		audit.Reasoning,
		audit.Summary,
		audit.CuratedAt,
		audit.PromptVersion,
		audit.ModelName,
		audit.MinifluxEntryID,
		audit.ArticleTitle,
		audit.ArticleContent,
		audit.ContentEmbedding,
		audit.CreatedAt,
		audit.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to save curation audit: %w", err)
	}

	return nil
}

func (db *DB) GetCurationAudits(limit int, offset int) ([]CurationAudit, error) {
	query := `
		SELECT id, article_url, recommendation, reasoning, summary, curated_at,
			   prompt_version, model_name, miniflux_entry_id, article_title,
			   article_content, content_embedding, created_at, updated_at
		FROM curation_audits
		ORDER BY curated_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := db.conn.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query curation audits: %w", err)
	}
	defer rows.Close()

	var audits []CurationAudit
	for rows.Next() {
		var audit CurationAudit
		err := rows.Scan(
			&audit.ID,
			&audit.ArticleURL,
			&audit.Recommendation,
			&audit.Reasoning,
			&audit.Summary,
			&audit.CuratedAt,
			&audit.PromptVersion,
			&audit.ModelName,
			&audit.MinifluxEntryID,
			&audit.ArticleTitle,
			&audit.ArticleContent,
			&audit.ContentEmbedding,
			&audit.CreatedAt,
			&audit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan curation audit: %w", err)
		}
		audits = append(audits, audit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating curation audits: %w", err)
	}

	return audits, nil
}

func (db *DB) GetCurationAuditsByRecommendation(recommendation string, limit int, offset int) ([]CurationAudit, error) {
	query := `
		SELECT id, article_url, recommendation, reasoning, summary, curated_at,
			   prompt_version, model_name, miniflux_entry_id, article_title,
			   article_content, content_embedding, created_at, updated_at
		FROM curation_audits
		WHERE recommendation = $1
		ORDER BY curated_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := db.conn.Query(query, recommendation, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query curation audits by recommendation: %w", err)
	}
	defer rows.Close()

	var audits []CurationAudit
	for rows.Next() {
		var audit CurationAudit
		err := rows.Scan(
			&audit.ID,
			&audit.ArticleURL,
			&audit.Recommendation,
			&audit.Reasoning,
			&audit.Summary,
			&audit.CuratedAt,
			&audit.PromptVersion,
			&audit.ModelName,
			&audit.MinifluxEntryID,
			&audit.ArticleTitle,
			&audit.ArticleContent,
			&audit.ContentEmbedding,
			&audit.CreatedAt,
			&audit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan curation audit: %w", err)
		}
		audits = append(audits, audit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating curation audits: %w", err)
	}

	return audits, nil
}

func (db *DB) GetCurationAuditByMinifluxID(minifluxEntryID int64) (*CurationAudit, error) {
	query := `
		SELECT id, article_url, recommendation, reasoning, summary, curated_at,
			   prompt_version, model_name, miniflux_entry_id, article_title,
			   article_content, content_embedding, created_at, updated_at
		FROM curation_audits
		WHERE miniflux_entry_id = $1
		LIMIT 1`

	var audit CurationAudit
	err := db.conn.QueryRow(query, minifluxEntryID).Scan(
		&audit.ID,
		&audit.ArticleURL,
		&audit.Recommendation,
		&audit.Reasoning,
		&audit.Summary,
		&audit.CuratedAt,
		&audit.PromptVersion,
		&audit.ModelName,
		&audit.MinifluxEntryID,
		&audit.ArticleTitle,
		&audit.ArticleContent,
		&audit.ContentEmbedding,
		&audit.CreatedAt,
		&audit.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No audit found
		}
		return nil, fmt.Errorf("failed to get curation audit by miniflux ID: %w", err)
	}

	return &audit, nil
}

func (db *DB) GetCurationAuditByURL(articleURL string) (*CurationAudit, error) {
	query := `
		SELECT id, article_url, recommendation, reasoning, summary, curated_at,
			   prompt_version, model_name, miniflux_entry_id, article_title,
			   article_content, content_embedding, created_at, updated_at
		FROM curation_audits
		WHERE article_url = $1
		ORDER BY curated_at DESC
		LIMIT 1`

	var audit CurationAudit
	err := db.conn.QueryRow(query, articleURL).Scan(
		&audit.ID,
		&audit.ArticleURL,
		&audit.Recommendation,
		&audit.Reasoning,
		&audit.Summary,
		&audit.CuratedAt,
		&audit.PromptVersion,
		&audit.ModelName,
		&audit.MinifluxEntryID,
		&audit.ArticleTitle,
		&audit.ArticleContent,
		&audit.ContentEmbedding,
		&audit.CreatedAt,
		&audit.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No audit found
		}
		return nil, fmt.Errorf("failed to get curation audit by URL: %w", err)
	}

	return &audit, nil
}
