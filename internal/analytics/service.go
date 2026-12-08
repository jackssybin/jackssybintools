package analytics

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
)

const RetentionDays = 180

var (
	ErrInvalidEvent        = errors.New("invalid analytics event")
	ErrResourceUnavailable = errors.New("analytics resource is unavailable")
	ErrInvalidRange        = errors.New("invalid analytics date range")
)

var dimensionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

var publicEvents = map[string]bool{
	"resource_view": true, "download_click": true, "auth_prompt_open": true,
	"wechat_qr_view": true, "wechat_open_app": true, "wechat_account_copy": true,
	"delivery_degraded": true,
}

var serverEvents = map[string]bool{
	"wechat_pair_start": true, "wechat_pair_success": true, "wechat_link_open": true,
	"login": true, "wechat_code_error": true, "download_authorized": true,
	"download_result": true, "cloud_delivery_sent": true, "cloud_link_click": true,
}

var funnelOrder = []string{
	"resource_view", "download_click", "auth_prompt_open", "wechat_qr_view",
	"wechat_pair_start", "wechat_pair_success", "login", "download_result", "cloud_link_click",
}

type Service struct {
	db     *database.DB
	secret []byte
	now    func() time.Time
}

type EventInput struct {
	Name         string
	Resource     string
	Entry        string
	Channel      string
	VisitorToken string
}

type Attribution struct {
	Entry   string
	Channel string
}

func NewAttribution(entry, channel string) (Attribution, error) {
	entry = strings.TrimSpace(entry)
	channel = strings.TrimSpace(channel)
	if entry == "" {
		entry = "direct"
	}
	if !validDimension(entry, 32) || (channel != "" && !validDimension(channel, 64)) {
		return Attribution{}, ErrInvalidEvent
	}
	return Attribution{Entry: entry, Channel: channel}, nil
}

type Event struct {
	Name         string
	ResourceID   int64
	ResourceSlug string
	Entry        string
	Channel      string
	VisitorHash  string
}

type Filter struct {
	From     string
	To       string
	Resource string
	Entry    string
	Channel  string
}

type Metric struct {
	Event    string `json:"event"`
	Count    int64  `json:"count"`
	Visitors int64  `json:"visitors"`
}

type Breakdown struct {
	Value    string `json:"value"`
	Count    int64  `json:"count"`
	Visitors int64  `json:"visitors"`
}

type Report struct {
	From        string      `json:"from"`
	To          string      `json:"to"`
	Resource    string      `json:"resource"`
	Entry       string      `json:"entry"`
	Channel     string      `json:"channel"`
	Funnel      []Metric    `json:"funnel"`
	Daily       []Breakdown `json:"daily"`
	Resources   []Breakdown `json:"resources"`
	Entries     []Breakdown `json:"entries"`
	Channels    []Breakdown `json:"channels"`
	GeneratedAt time.Time   `json:"generatedAt"`
}

func New(db *database.DB, secret string) *Service {
	return &Service{db: db, secret: []byte(secret), now: time.Now}
}

func VisitorHash(secret []byte, value string) string {
	if value == "" {
		return ""
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("analytics-visitor"))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func InsertTx(ctx context.Context, tx *sql.Tx, event Event, now time.Time) error {
	if !publicEvents[event.Name] && !serverEvents[event.Name] {
		return ErrInvalidEvent
	}
	if event.Entry == "" {
		event.Entry = "direct"
	}
	if !validDimension(event.Entry, 32) || (event.Channel != "" && !validDimension(event.Channel, 64)) || len(event.VisitorHash) > 64 {
		return ErrInvalidEvent
	}
	if event.ResourceID > 0 && event.ResourceSlug == "" {
		if err := tx.QueryRowContext(ctx, "SELECT slug FROM resources WHERE id = ?", event.ResourceID).Scan(&event.ResourceSlug); err != nil {
			return err
		}
	}
	if event.ResourceID == 0 {
		event.ResourceSlug = ""
	}
	now = now.UTC()
	_, err := tx.ExecContext(ctx, `INSERT INTO analytics_events
		(event_name, resource_id, resource_slug, entry, channel, visitor_hash, occurred_on, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, event.Name, nullableID(event.ResourceID), event.ResourceSlug,
		event.Entry, event.Channel, event.VisitorHash, now.Format("2006-01-02"), now.Format(time.RFC3339Nano))
	return err
}

func (s *Service) Track(ctx context.Context, input EventInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Resource = strings.TrimSpace(input.Resource)
	input.Entry = strings.TrimSpace(input.Entry)
	input.Channel = strings.TrimSpace(input.Channel)
	if !publicEvents[input.Name] || !validDimension(input.Resource, 64) ||
		(input.Entry != "" && !validDimension(input.Entry, 32)) || (input.Channel != "" && !validDimension(input.Channel, 64)) {
		return ErrInvalidEvent
	}
	now := s.now().UTC()
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var resourceID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM resources WHERE slug = ? AND status = 'published'", input.Resource).Scan(&resourceID); err != nil {
			if err == sql.ErrNoRows {
				return ErrResourceUnavailable
			}
			return err
		}
		return InsertTx(ctx, tx, Event{
			Name: input.Name, ResourceID: resourceID, ResourceSlug: input.Resource,
			Entry: input.Entry, Channel: input.Channel, VisitorHash: VisitorHash(s.secret, input.VisitorToken),
		}, now)
	})
}

func (s *Service) Report(ctx context.Context, filter Filter) (Report, error) {
	now := s.now().UTC()
	if filter.From == "" {
		filter.From = now.AddDate(0, 0, -29).Format("2006-01-02")
	}
	if filter.To == "" {
		filter.To = now.Format("2006-01-02")
	}
	from, errFrom := time.Parse("2006-01-02", filter.From)
	to, errTo := time.Parse("2006-01-02", filter.To)
	if errFrom != nil || errTo != nil || from.After(to) || to.Sub(from) > 366*24*time.Hour {
		return Report{}, ErrInvalidRange
	}
	if (filter.Resource != "" && !validDimension(filter.Resource, 64)) ||
		(filter.Entry != "" && !validDimension(filter.Entry, 32)) || (filter.Channel != "" && !validDimension(filter.Channel, 64)) {
		return Report{}, ErrInvalidEvent
	}
	where, args := reportWhere(filter)
	report := Report{From: filter.From, To: filter.To, Resource: filter.Resource, Entry: filter.Entry, Channel: filter.Channel, GeneratedAt: now}
	counts := make(map[string]Metric)
	rows, err := s.db.SQL.QueryContext(ctx, `SELECT event_name, COUNT(*), COUNT(DISTINCT NULLIF(visitor_hash, ''))
		FROM analytics_events WHERE `+where+` GROUP BY event_name`, args...)
	if err != nil {
		return Report{}, err
	}
	for rows.Next() {
		var metric Metric
		if err := rows.Scan(&metric.Event, &metric.Count, &metric.Visitors); err != nil {
			rows.Close()
			return Report{}, err
		}
		counts[metric.Event] = metric
	}
	if err := rows.Close(); err != nil {
		return Report{}, err
	}
	report.Funnel = make([]Metric, 0, len(funnelOrder))
	for _, name := range funnelOrder {
		metric := counts[name]
		metric.Event = name
		report.Funnel = append(report.Funnel, metric)
	}
	if report.Daily, err = s.breakdown(ctx, "occurred_on", "occurred_on", where, args); err != nil {
		return Report{}, err
	}
	if report.Resources, err = s.breakdown(ctx, "NULLIF(resource_slug, '')", "count DESC", where, args); err != nil {
		return Report{}, err
	}
	if report.Entries, err = s.breakdown(ctx, "entry", "count DESC", where, args); err != nil {
		return Report{}, err
	}
	if report.Channels, err = s.breakdown(ctx, "NULLIF(channel, '')", "count DESC", where, args); err != nil {
		return Report{}, err
	}
	return report, nil
}

func (s *Service) breakdown(ctx context.Context, expression, order string, where string, args []any) ([]Breakdown, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `SELECT COALESCE(`+expression+`, '(未设置)') AS dimension, COUNT(*) AS count,
		COUNT(DISTINCT NULLIF(visitor_hash, '')) AS visitors FROM analytics_events WHERE `+where+`
		GROUP BY dimension ORDER BY `+order+`, dimension LIMIT 100`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Breakdown, 0)
	for rows.Next() {
		var item Breakdown
		if err := rows.Scan(&item.Value, &item.Count, &item.Visitors); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) Cleanup(ctx context.Context) (map[string]int64, error) {
	now := s.now().UTC()
	summary := make(map[string]int64)
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		statements := []struct {
			name  string
			query string
			since time.Time
		}{
			{"analytics_events", "DELETE FROM analytics_events WHERE created_at < ?", now.AddDate(0, 0, -RetentionDays)},
			{"delivery_logs", "DELETE FROM delivery_logs WHERE created_at < ?", now.AddDate(0, 0, -RetentionDays)},
			{"delivery_grants", "DELETE FROM delivery_grants WHERE expires_at < ?", now.AddDate(0, 0, -7)},
			{"pairing_intents", "DELETE FROM pairing_intents WHERE created_at < ?", now.AddDate(0, 0, -RetentionDays)},
			{"manual_codes", "DELETE FROM manual_codes WHERE expires_at < ?", now.AddDate(0, 0, -30)},
			{"one_time_tickets", "DELETE FROM one_time_tickets WHERE expires_at < ?", now.AddDate(0, 0, -30)},
			{"user_sessions", "DELETE FROM user_sessions WHERE expires_at < ?", now.AddDate(0, 0, -7)},
			{"admin_sessions", "DELETE FROM admin_sessions WHERE expires_at < ?", now.AddDate(0, 0, -30)},
			{"wechat_message_receipts", "DELETE FROM wechat_message_receipts WHERE expires_at < ?", now.AddDate(0, 0, -7)},
			{"browser_states", "DELETE FROM browser_states WHERE last_used_at < ? AND NOT EXISTS (SELECT 1 FROM pairing_intents WHERE browser_state_id = browser_states.id)", now.AddDate(0, 0, -90)},
		}
		for _, statement := range statements {
			result, err := tx.ExecContext(ctx, statement.query, statement.since.Format(time.RFC3339Nano))
			if err != nil {
				return fmt.Errorf("cleanup %s: %w", statement.name, err)
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			summary[statement.name] = count
		}
		return nil
	})
	return summary, err
}

func reportWhere(filter Filter) (string, []any) {
	clauses := []string{"occurred_on >= ?", "occurred_on <= ?"}
	args := []any{filter.From, filter.To}
	if filter.Resource != "" {
		clauses = append(clauses, "resource_slug = ?")
		args = append(args, filter.Resource)
	}
	if filter.Entry != "" {
		clauses = append(clauses, "entry = ?")
		args = append(args, filter.Entry)
	}
	if filter.Channel != "" {
		clauses = append(clauses, "channel = ?")
		args = append(args, filter.Channel)
	}
	return strings.Join(clauses, " AND "), args
}

func validDimension(value string, maximum int) bool {
	return len(value) > 0 && len(value) <= maximum && dimensionPattern.MatchString(value)
}

func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}
