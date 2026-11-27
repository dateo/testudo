package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// The assistant's conversations (docs/decisions/0034-ai-assistant.md, AI6):
// node-local, read by their owner only. A turn keeps the question, the
// answer's text and the A2UI it was shown as, and its tool calls as
// digests: the tool, the IDs it returned, size and hash, never the bodies.
const assistantSchema = `
CREATE TABLE IF NOT EXISTS assistant_conversation (
    id       TEXT PRIMARY KEY,
    owner    TEXT NOT NULL,
    title    TEXT NOT NULL DEFAULT '',
    site     TEXT NOT NULL DEFAULT '',
    endpoint TEXT NOT NULL DEFAULT '',
    created  INTEGER NOT NULL,
    updated  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_assistant_conv_owner ON assistant_conversation(owner, updated);
CREATE TABLE IF NOT EXISTS assistant_turn (
    conv              TEXT NOT NULL,
    seq               INTEGER NOT NULL,
    ts                INTEGER NOT NULL,
    owner             TEXT NOT NULL,
    site              TEXT NOT NULL DEFAULT '',
    question          TEXT NOT NULL,
    answer            TEXT NOT NULL DEFAULT '',
    a2ui              TEXT NOT NULL DEFAULT '',
    steps             TEXT NOT NULL DEFAULT '[]',
    endpoint          TEXT NOT NULL DEFAULT '',
    location          TEXT NOT NULL DEFAULT '',
    model             TEXT NOT NULL DEFAULT '',
    prompt_tokens     INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    cost              REAL NOT NULL DEFAULT 0,
    latency_ms        INTEGER NOT NULL DEFAULT 0,
    status            TEXT NOT NULL DEFAULT 'ok',
    PRIMARY KEY (conv, seq)
);
CREATE INDEX IF NOT EXISTS idx_assistant_turn_owner ON assistant_turn(owner, ts);
CREATE INDEX IF NOT EXISTS idx_assistant_turn_site ON assistant_turn(site, location, ts);
CREATE TABLE IF NOT EXISTS assistant_proposal (
    id      TEXT PRIMARY KEY,
    conv    TEXT NOT NULL,
    owner   TEXT NOT NULL,
    ts      INTEGER NOT NULL,
    title   TEXT NOT NULL DEFAULT '',
    ops     TEXT NOT NULL,
    hash    TEXT NOT NULL,
    status  TEXT NOT NULL DEFAULT 'proposed',
    decided INTEGER NOT NULL DEFAULT 0,
    changeset TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_assistant_proposal_owner ON assistant_proposal(owner, ts);
`

// AssistantProposal is a change the assistant drafted (AI6): the ops a
// person may add to a change set, bound to their hash. It is never applied
// by the assistant; status is proposed, accepted or dismissed.
type AssistantProposal struct {
	ID        string    `json:"id"`
	Conv      string    `json:"-"`
	Owner     string    `json:"-"`
	TS        time.Time `json:"ts"`
	Title     string    `json:"title"`
	Ops       string    `json:"ops"` // JSON: []confstore.Op
	Hash      string    `json:"hash"`
	Status    string    `json:"status"`
	Decided   time.Time `json:"decided,omitzero"`
	ChangeSet string    `json:"changeset,omitempty"`
}

// AddAssistantProposal stores a proposal.
func (s *Store) AddAssistantProposal(ctx context.Context, p AssistantProposal) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO assistant_proposal (id, conv, owner, ts, title, ops, hash, status) VALUES (?, ?, ?, ?, ?, ?, ?, 'proposed')`,
		p.ID, p.Conv, p.Owner, p.TS.UnixMilli(), p.Title, p.Ops, p.Hash)
	return err
}

// AssistantProposalOf is one of an owner's proposals.
func (s *Store) AssistantProposalOf(ctx context.Context, id, owner string) (AssistantProposal, error) {
	var p AssistantProposal
	var ts, decided int64
	err := s.db.QueryRowContext(ctx, `SELECT id, conv, owner, ts, title, ops, hash, status, decided, changeset FROM assistant_proposal WHERE id = ? AND owner = ?`, id, owner).
		Scan(&p.ID, &p.Conv, &p.Owner, &ts, &p.Title, &p.Ops, &p.Hash, &p.Status, &decided, &p.ChangeSet)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	p.TS = time.UnixMilli(ts)
	if decided > 0 {
		p.Decided = time.UnixMilli(decided)
	}
	return p, err
}

// ErrDecided: the proposal was accepted or dismissed already, or its hash
// is not the one given.
var ErrDecided = errors.New("the proposal was decided already, or it is not the one shown")

// DecideAssistantProposal moves a proposed proposal of an owner, with this
// hash, to accepted or dismissed, once.
func (s *Store) DecideAssistantProposal(ctx context.Context, id, owner, hash, status, changeset string, at time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE assistant_proposal SET status = ?, decided = ?, changeset = ? WHERE id = ? AND owner = ? AND hash = ? AND status = 'proposed'`,
		status, at.UnixMilli(), changeset, id, owner, hash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrDecided
	}
	return nil
}

// AssistantConversation is one conversation's header.
type AssistantConversation struct {
	ID       string    `json:"id"`
	Owner    string    `json:"-"`
	Title    string    `json:"title"`
	Site     string    `json:"site,omitempty"`
	Endpoint string    `json:"endpoint,omitempty"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
}

// AssistantTurn is one question and its answer.
type AssistantTurn struct {
	Conv             string    `json:"-"`
	Seq              int       `json:"seq"`
	TS               time.Time `json:"ts"`
	Owner            string    `json:"-"`
	Site             string    `json:"-"`
	Question         string    `json:"question"`
	Answer           string    `json:"answer"`
	A2UI             string    `json:"a2ui"`  // the JSON array of messages shown
	Steps            string    `json:"steps"` // JSON: the tool calls as digests
	Endpoint         string    `json:"endpoint,omitempty"`
	Location         string    `json:"location,omitempty"`
	Model            string    `json:"model,omitempty"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	Cost             float64   `json:"cost,omitempty"`
	LatencyMS        int64     `json:"latency_ms"`
	Status           string    `json:"status"`
}

// ErrNotFound: no such conversation of this owner.
var ErrNotFound = errors.New("not found")

// CreateAssistantConversation stores a new conversation.
func (s *Store) CreateAssistantConversation(ctx context.Context, c AssistantConversation) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO assistant_conversation(id, owner, title, site, endpoint, created, updated) VALUES(?,?,?,?,?,?,?)`,
		c.ID, c.Owner, c.Title, c.Site, c.Endpoint, c.Created.UnixMilli(), c.Updated.UnixMilli())
	return err
}

// AssistantConversations are an owner's conversations, newest first.
func (s *Store) AssistantConversations(ctx context.Context, owner string, limit int) ([]AssistantConversation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, site, endpoint, created, updated FROM assistant_conversation WHERE owner = ? ORDER BY updated DESC LIMIT ?`, owner, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssistantConversation
	for rows.Next() {
		var c AssistantConversation
		var cr, up int64
		if err := rows.Scan(&c.ID, &c.Title, &c.Site, &c.Endpoint, &cr, &up); err != nil {
			return nil, err
		}
		c.Owner, c.Created, c.Updated = owner, time.UnixMilli(cr), time.UnixMilli(up)
		out = append(out, c)
	}
	return out, rows.Err()
}

// AssistantConversation is one of an owner's conversations with its turns.
func (s *Store) AssistantConversation(ctx context.Context, id, owner string) (AssistantConversation, []AssistantTurn, error) {
	var c AssistantConversation
	var cr, up int64
	err := s.db.QueryRowContext(ctx, `SELECT id, title, site, endpoint, created, updated FROM assistant_conversation WHERE id = ? AND owner = ?`, id, owner).
		Scan(&c.ID, &c.Title, &c.Site, &c.Endpoint, &cr, &up)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil, ErrNotFound
	}
	if err != nil {
		return c, nil, err
	}
	c.Owner, c.Created, c.Updated = owner, time.UnixMilli(cr), time.UnixMilli(up)
	rows, err := s.db.QueryContext(ctx, `SELECT seq, ts, question, answer, a2ui, steps, endpoint, location, model, prompt_tokens, completion_tokens, cost, latency_ms, status
		FROM assistant_turn WHERE conv = ? ORDER BY seq`, id)
	if err != nil {
		return c, nil, err
	}
	defer rows.Close()
	var turns []AssistantTurn
	for rows.Next() {
		var t AssistantTurn
		var ts int64
		if err := rows.Scan(&t.Seq, &ts, &t.Question, &t.Answer, &t.A2UI, &t.Steps, &t.Endpoint, &t.Location, &t.Model, &t.PromptTokens, &t.CompletionTokens, &t.Cost, &t.LatencyMS, &t.Status); err != nil {
			return c, nil, err
		}
		t.Conv, t.Owner, t.TS = id, owner, time.UnixMilli(ts)
		turns = append(turns, t)
	}
	return c, turns, rows.Err()
}

// AddAssistantTurn stores a turn as the conversation's next and names
// the conversation after its first question.
func (s *Store) AddAssistantTurn(ctx context.Context, t AssistantTurn) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var title string
	if err := tx.QueryRowContext(ctx, `SELECT title FROM assistant_conversation WHERE id = ? AND owner = ?`, t.Conv, t.Owner).Scan(&title); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	var seq int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) + 1 FROM assistant_turn WHERE conv = ?`, t.Conv).Scan(&seq); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO assistant_turn(conv, seq, ts, owner, site, question, answer, a2ui, steps, endpoint, location, model, prompt_tokens, completion_tokens, cost, latency_ms, status)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.Conv, seq, t.TS.UnixMilli(), t.Owner, t.Site, t.Question, t.Answer, t.A2UI, t.Steps,
		t.Endpoint, t.Location, t.Model, t.PromptTokens, t.CompletionTokens, t.Cost, t.LatencyMS, t.Status); err != nil {
		return 0, err
	}
	if title == "" {
		title = t.Question
		if r := []rune(title); len(r) > 80 {
			title = string(r[:79]) + "…"
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE assistant_conversation SET updated = ?, title = ? WHERE id = ?`, t.TS.UnixMilli(), title, t.Conv); err != nil {
		return 0, err
	}
	return seq, tx.Commit()
}

// DeleteAssistantConversation removes one of an owner's conversations.
func (s *Store) DeleteAssistantConversation(ctx context.Context, id, owner string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM assistant_conversation WHERE id = ? AND owner = ?`, id, owner)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM assistant_turn WHERE conv = ?`, id); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM assistant_proposal WHERE conv = ?`, id)
	return err
}

// AssistantUsage is how many turns and tokens an owner used since a time.
func (s *Store) AssistantUsage(ctx context.Context, owner string, since time.Time) (turns, tokens int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(prompt_tokens + completion_tokens), 0) FROM assistant_turn WHERE owner = ? AND ts >= ?`,
		owner, since.UnixMilli()).Scan(&turns, &tokens)
	return
}

// AssistantSiteUsage is how many turns, tokens and failed turns a site had
// since a time (the health view).
func (s *Store) AssistantSiteUsage(ctx context.Context, site string, since time.Time) (turns, tokens, failed int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(prompt_tokens + completion_tokens), 0), COALESCE(SUM(CASE WHEN status = 'ok' THEN 0 ELSE 1 END), 0)
		FROM assistant_turn WHERE site = ? AND ts >= ?`, site, since.UnixMilli()).Scan(&turns, &tokens, &failed)
	return
}

// AssistantCloudSpend is what cloud models cost a site since a time.
func (s *Store) AssistantCloudSpend(ctx context.Context, site string, since time.Time) (float64, error) {
	var v float64
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(cost), 0) FROM assistant_turn WHERE site = ? AND location = 'cloud' AND ts >= ?`, site, since.UnixMilli()).Scan(&v)
	return v, err
}

// PruneAssistant removes conversations not updated since before.
func (s *Store) PruneAssistant(ctx context.Context, before time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM assistant_turn WHERE conv IN (SELECT id FROM assistant_conversation WHERE updated < ?)`, before.UnixMilli()); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM assistant_proposal WHERE conv IN (SELECT id FROM assistant_conversation WHERE updated < ?)`, before.UnixMilli()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM assistant_conversation WHERE updated < ?`, before.UnixMilli())
	return err
}

// DeleteAssistantOwner removes every conversation of a person who is
// deleted.
func (s *Store) DeleteAssistantOwner(ctx context.Context, owner string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM assistant_turn WHERE owner = ?`, owner); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM assistant_proposal WHERE owner = ?`, owner); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM assistant_conversation WHERE owner = ?`, owner)
	return err
}
