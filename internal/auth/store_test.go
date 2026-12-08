package auth

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/database"
)

func TestPairingLoginLifecycle(t *testing.T) {
	ctx := context.Background()
	store, db := newAuthTestStore(t)
	pairing, err := store.CreatePairing(ctx, "", "life", analytics.Attribution{Entry: "bilibili", Channel: "video_20261122_papermorph"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pairing.Code) != 6 || pairing.BrowserToken == "" || pairing.Status != "waiting" {
		t.Fatalf("unexpected pairing: %+v", pairing)
	}
	subject := store.SubjectHash("app-id", "raw-openid")
	if err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		return store.PairWithCodeTx(ctx, tx, subject, pairing.Code)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.PollPairing(ctx, pairing.ID, "wrong-browser"); err == nil {
		t.Fatal("another browser must not poll this pairing")
	}
	loggedIn, err := store.PollPairing(ctx, pairing.ID, pairing.BrowserToken)
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.Status != "logged_in" || loggedIn.SessionToken == "" || loggedIn.ReturnPath != "/download/life/" {
		t.Fatalf("unexpected login result: %+v", loggedIn)
	}
	if _, err := store.LookupSession(ctx, loggedIn.SessionToken); err != nil {
		t.Fatal(err)
	}
	recovered, err := store.PollPairing(ctx, pairing.ID, pairing.BrowserToken)
	if err != nil || recovered.SessionToken == "" {
		t.Fatalf("repeated polling must recover the browser session: %+v, %v", recovered, err)
	}
	var loginEvents int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM analytics_events WHERE event_name = 'login'").Scan(&loginEvents); err != nil {
		t.Fatal(err)
	}
	if loginEvents != 1 {
		t.Fatalf("repeated polling recorded %d login conversions", loginEvents)
	}
	rows, err := db.SQL.QueryContext(ctx, "SELECT event_name, entry, channel FROM analytics_events WHERE event_name IN ('wechat_pair_start', 'wechat_pair_success', 'login')")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var attributedEvents int
	for rows.Next() {
		var name, entry, channel string
		if err := rows.Scan(&name, &entry, &channel); err != nil {
			t.Fatal(err)
		}
		if entry != "bilibili" || channel != "video_20261122_papermorph" {
			t.Fatalf("%s lost attribution: %s / %s", name, entry, channel)
		}
		attributedEvents++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if attributedEvents != 3 {
		t.Fatalf("attributed events = %d, want 3", attributedEvents)
	}
	var codeHash, sessionHash string
	if err := db.SQL.QueryRowContext(ctx, "SELECT code_hash FROM pairing_intents WHERE id = ?", pairing.ID).Scan(&codeHash); err != nil {
		t.Fatal(err)
	}
	if err := db.SQL.QueryRowContext(ctx, "SELECT token_hash FROM user_sessions").Scan(&sessionHash); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(codeHash, pairing.Code) || sessionHash == loggedIn.SessionToken {
		t.Fatal("raw credentials stored in the database")
	}
	var identities int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM wechat_identities WHERE subject_hash = ?", subject).Scan(&identities); err != nil {
		t.Fatal(err)
	}
	if identities != 1 {
		t.Fatalf("identity count = %d", identities)
	}
}

func TestTicketIsSingleUseAndDoesNotSwitchExistingSession(t *testing.T) {
	ctx := context.Background()
	store, db := newAuthTestStore(t)
	firstSubject := store.SubjectHash("app-id", "first-user")
	secondSubject := store.SubjectHash("app-id", "second-user")
	var ticket Ticket
	if err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var err error
		ticket, err = store.CreateTicketTx(ctx, tx, firstSubject, "生活")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	manual, err := createManualCode(ctx, store, db, secondSubject)
	if err != nil {
		t.Fatal(err)
	}
	current, err := store.RedeemManual(ctx, "", manual)
	if err != nil {
		t.Fatal(err)
	}
	result, err := store.RedeemTicket(ctx, ticket.Token, current.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "logged_in" || result.SessionToken != "" || result.ReturnPath != "/download/life/" {
		t.Fatalf("unexpected ticket result: %+v", result)
	}
	var sessions int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM user_sessions").Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 1 {
		t.Fatal("ticket silently switched or added an identity session")
	}
	if _, err := store.RedeemTicket(ctx, ticket.Token, ""); err == nil {
		t.Fatal("used ticket must not be redeemed twice")
	}
}

func TestManualAndPairingCodesAreNotInterchangeable(t *testing.T) {
	ctx := context.Background()
	store, db := newAuthTestStore(t)
	subject := store.SubjectHash("app-id", "user")
	manual, err := createManualCode(ctx, store, db, subject)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		return store.PairWithCodeTx(ctx, tx, subject, manual)
	}); err == nil {
		t.Fatal("manual code must not complete a browser pairing")
	}
	pairing, err := store.CreatePairing(ctx, "", "life", analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RedeemManual(ctx, pairing.BrowserToken, pairing.Code); err == nil {
		t.Fatal("pairing code must not redeem as a manual code")
	}
	result, err := store.RedeemManual(ctx, pairing.BrowserToken, manual)
	if err != nil || result.Status != "logged_in" {
		t.Fatalf("manual login = %+v, %v", result, err)
	}
}

func TestExpiredPairingCannotBeConsumed(t *testing.T) {
	ctx := context.Background()
	store, db := newAuthTestStore(t)
	now := time.Now().UTC()
	store.now = func() time.Time { return now }
	pairing, err := store.CreatePairing(ctx, "", "life", analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(PairingDuration + time.Second)
	if err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		return store.PairWithCodeTx(ctx, tx, store.SubjectHash("app", "user"), pairing.Code)
	}); err == nil {
		t.Fatal("expired pairing must not be consumed")
	}
	polled, err := store.PollPairing(ctx, pairing.ID, pairing.BrowserToken)
	if err != nil {
		t.Fatal(err)
	}
	if polled.Status != "expired" {
		t.Fatalf("pairing status = %q", polled.Status)
	}
}

func createManualCode(ctx context.Context, store *Store, db *database.DB, subject string) (string, error) {
	var code string
	err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var err error
		code, err = store.CreateManualCodeTx(ctx, tx, subject)
		return err
	})
	return code, err
}

func newAuthTestStore(t *testing.T) (*Store, *database.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(db, "test-identity-secret-with-32-characters", "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = db.SQL.ExecContext(ctx, `INSERT INTO resources(
		slug, resource_type, title, detail, status, download_policy, resource_keyword,
		source_name, source_url, license_name, license_url, created_at, updated_at
	) VALUES ('life', 'book', '人生指南', '详情', 'published', 'wechat', '生活', 'source', 'https://example.com', 'CC BY 4.0', 'https://example.com/license', ?, ?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	return store, db
}
