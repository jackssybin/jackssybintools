package resource

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func (s *Store) CreateCategory(ctx context.Context, name, slug string) (Taxonomy, error) {
	return s.createTaxonomy(ctx, "categories", name, slug)
}

func (s *Store) CreateTag(ctx context.Context, name, slug string) (Taxonomy, error) {
	return s.createTaxonomy(ctx, "tags", name, slug)
}

func (s *Store) createTaxonomy(ctx context.Context, table, name, slug string) (Taxonomy, error) {
	name = strings.TrimSpace(name)
	slug = strings.ToLower(strings.TrimSpace(slug))
	if name == "" || !slugPattern.MatchString(slug) {
		return Taxonomy{}, ErrInvalidTaxonomy
	}
	now := s.timestamp()
	var id int64
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var result sql.Result
		var err error
		if table == "categories" {
			result, err = tx.ExecContext(ctx, "INSERT INTO categories(name, slug, sort_order, status, created_at) VALUES (?, ?, 100, 'active', ?)", name, slug, now)
		} else {
			result, err = tx.ExecContext(ctx, "INSERT INTO tags(name, slug, status, created_at) VALUES (?, ?, 'active', ?)", name, slug, now)
		}
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		return err
	})
	if err != nil {
		return Taxonomy{}, err
	}
	return Taxonomy{ID: id, Name: name, Slug: slug, SortOrder: 100, Status: "active"}, nil
}

func (s *Store) ListCategories(ctx context.Context) ([]Taxonomy, error) {
	return s.listTaxonomy(ctx, "categories")
}

func (s *Store) ListTags(ctx context.Context) ([]Taxonomy, error) {
	return s.listTaxonomy(ctx, "tags")
}

func (s *Store) listTaxonomy(ctx context.Context, table string) ([]Taxonomy, error) {
	query := "SELECT id, name, slug, status FROM " + table + " WHERE status = 'active' ORDER BY name"
	if table == "categories" {
		query = "SELECT id, name, slug, status FROM categories WHERE status = 'active' ORDER BY sort_order, name"
	}
	rows, err := s.db.SQL.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Taxonomy, 0)
	for rows.Next() {
		var item Taxonomy
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

var ErrInvalidTaxonomy = errors.New("invalid taxonomy")
