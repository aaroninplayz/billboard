package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"thebillboard/pkg/db"
	"thebillboard/pkg/models"
	"thebillboard/pkg/security"
)

var ErrNotFound = errors.New("not found")
var ErrMaxRenewals = errors.New("maximum renewals reached (3)")

type boardCacheEntry struct {
	items     []models.Opportunity
	total     int
	expiresAt time.Time
}

// Store wraps database queries for The Billboard (PostgreSQL or SQLite).
type Store struct {
	db        *sql.DB
	isPG      bool
	piiSecret string
	cacheMu   sync.RWMutex
	cache     map[string]boardCacheEntry
}

// SetPIISecret configures the AES-256-GCM key used to encrypt/decrypt applicant PII at rest.
func (s *Store) SetPIISecret(secret string) {
	s.piiSecret = secret
}

// New creates a Store backed by conn.
func New(conn *sql.DB) *Store {
	return &Store{
		db:    conn,
		isPG:  db.IsPostgres(conn),
		cache: make(map[string]boardCacheEntry),
	}
}

func (s *Store) invalidateBoardCache() {
	s.cacheMu.Lock()
	s.cache = make(map[string]boardCacheEntry)
	s.cacheMu.Unlock()
}

// DB returns the underlying database handle.
func (s *Store) DB() *sql.DB { return s.db }

// IsPostgres reports whether this Store targets PostgreSQL.
func (s *Store) IsPostgres() bool { return s.isPG }

func (s *Store) query(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, db.Rebind(q, s.isPG), args...)
}

func (s *Store) queryRow(ctx context.Context, q string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, db.Rebind(q, s.isPG), args...)
}

func (s *Store) exec(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, db.Rebind(q, s.isPG), args...)
}

const oppSelectCols = `
	id, category, title, organizer_name, organizer_email, mode, location, eligibility, description,
	pay_type, pay_display, duration_or_shift, certificate_support, event_date, event_time,
	category_details, apply_mode, external_url, direct_contact, status, flag_reason, rejection_reason,
	manage_token, renewals_count, views_count, clicks_count, reminded_7d, reminded_1d,
	created_at, approved_at, expires_at, grace_until
`

func scanOpp(row interface {
	Scan(dest ...any) error
}) (models.Opportunity, error) {
	var o models.Opportunity
	var r7, r1 int
	var appAt, expAt, graceAt sql.NullTime
	err := row.Scan(
		&o.ID, &o.Category, &o.Title, &o.OrganizerName, &o.OrganizerEmail,
		&o.Mode, &o.Location, &o.Eligibility, &o.Description,
		&o.PayType, &o.PayDisplay, &o.DurationOrShift, &o.CertificateSupport,
		&o.EventDate, &o.EventTime, &o.CategoryDetails, &o.ApplyMode, &o.ExternalURL, &o.DirectContact,
		&o.Status, &o.FlagReason, &o.RejectionReason, &o.ManageToken,
		&o.RenewalsCount, &o.ViewsCount, &o.ClicksCount, &r7, &r1,
		&o.CreatedAt, &appAt, &expAt, &graceAt,
	)
	if err != nil {
		return o, err
	}
	o.Reminded7d = r7 == 1
	o.Reminded1d = r1 == 1
	if appAt.Valid {
		t := appAt.Time
		o.ApprovedAt = &t
	}
	if expAt.Valid {
		t := expAt.Time
		o.ExpiresAt = &t
	}
	if graceAt.Valid {
		t := graceAt.Time
		o.GraceUntil = &t
	}
	return o, nil
}

var searchSynonyms = map[string][]string{
	"coding":     {"python", "java", "web", "frontend", "software", "html", "css", "dsa", "foss"},
	"code":       {"python", "java", "web", "frontend", "software", "html", "css", "dsa"},
	"programming": {"python", "java", "web", "software", "dsa", "spoken tutorial"},
	"ai":         {"artificial intelligence", "machine learning", "ml", "llm", "data"},
	"ml":         {"machine learning", "ai", "data"},
	"govt":       {"nsdc", "pmkvy", "nsti", "nats", "naps", "aicte", "ksdc", "isro", "hal", "iti", "swayam"},
	"government": {"nsdc", "pmkvy", "nsti", "nats", "naps", "aicte", "ksdc", "isro", "hal", "iti"},
	"electric":   {"electrical", "wiring", "solar", "hvac", "ev", "electronics"},
	"repair":     {"technician", "service", "mechanic", "hvac", "maintenance"},
	"money":      {"stipend", "paid", "salary", "₹"},
	"design":     {"graphic", "print", "canva", "media", "flyers"},
	"accounting": {"tally", "gst", "accounts", "budgeting", "spreadsheet"},
}

func expandSearchTerms(q string) [][]string {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(q)))
	groups := make([][]string, 0, len(words))
	for _, w := range words {
		group := []string{w}
		if syns, ok := searchSynonyms[w]; ok {
			group = append(group, syns...)
		}
		groups = append(groups, group)
	}
	return groups
}

// ListPublicOpportunities returns paginated live, unexpired opportunities with synonym-expanded relevance ranking.
func (s *Store) ListPublicOpportunities(ctx context.Context, f models.OpportunityFilter) ([]models.Opportunity, int, error) {
	var where []string
	var args []any

	where = append(where, "status = 'live'")
	where = append(where, "(expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)")

	if f.Category != "" && f.Category != "all" {
		where = append(where, "category = ?")
		args = append(args, f.Category)
	}
	if f.Mode != "" && f.Mode != "all" {
		where = append(where, "mode = ?")
		args = append(args, f.Mode)
	}
	if f.PayType != "" && f.PayType != "all" {
		where = append(where, "pay_type = ?")
		args = append(args, f.PayType)
	}
	if f.Location != "" && f.Location != "all" {
		where = append(where, "LOWER(location) LIKE ?")
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(f.Location))+"%")
	}

	q := strings.TrimSpace(f.Query)
	orderSQL := "ORDER BY COALESCE(approved_at, created_at) DESC, id DESC"
	if q != "" {
		groups := expandSearchTerms(q)
		var groupClauses []string
		var scoreParts []string
		for _, grp := range groups {
			var termClauses []string
			for _, term := range grp {
				pat := "%" + term + "%"
				termClauses = append(termClauses, "(LOWER(title) LIKE ? OR LOWER(organizer_name) LIKE ? OR LOWER(category) LIKE ? OR LOWER(eligibility) LIKE ? OR LOWER(description) LIKE ? OR LOWER(location) LIKE ?)")
				args = append(args, pat, pat, pat, pat, pat, pat)
			}
			groupClauses = append(groupClauses, "("+strings.Join(termClauses, " OR ")+")")
		}
		where = append(where, strings.Join(groupClauses, " AND "))

		// Weighted relevance score: exact title/org matches rank highest
		patFull := "%" + strings.ToLower(q) + "%"
		scoreParts = append(scoreParts, "(CASE WHEN LOWER(title) LIKE ? THEN 10 ELSE 0 END)")
		scoreParts = append(scoreParts, "(CASE WHEN LOWER(organizer_name) LIKE ? THEN 6 ELSE 0 END)")
		scoreParts = append(scoreParts, "(CASE WHEN LOWER(eligibility) LIKE ? THEN 3 ELSE 0 END)")
		scoreParts = append(scoreParts, "(CASE WHEN LOWER(description) LIKE ? THEN 2 ELSE 0 END)")
		orderSQL = "ORDER BY (" + strings.Join(scoreParts, " + ") + ") DESC, COALESCE(approved_at, created_at) DESC, id DESC"

		whereSQL := strings.Join(where, " AND ")
		var total int
		countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM opportunities WHERE %s`, whereSQL)
		if err := s.queryRow(ctx, countSQL, args...).Scan(&total); err != nil {
			return nil, 0, err
		}

		const pageSize = 15
		page := f.Page
		if page < 1 {
			page = 1
		}
		offset := (page - 1) * pageSize
		query := fmt.Sprintf(`SELECT %s FROM opportunities WHERE %s %s LIMIT ? OFFSET ?`, oppSelectCols, whereSQL, orderSQL)
		queryArgs := append(append([]any{}, args...), patFull, patFull, patFull, patFull, pageSize, offset)
		return s.execOppPageQuery(ctx, query, queryArgs, q, page, total)
	}

	whereSQL := strings.Join(where, " AND ")
	cacheKey := fmt.Sprintf("%s|%s|%s|%s|%d", f.Category, f.Mode, f.PayType, strings.ToLower(strings.TrimSpace(f.Location)), f.Page)
	s.cacheMu.RLock()
	if ent, ok := s.cache[cacheKey]; ok && time.Now().Before(ent.expiresAt) {
		out := make([]models.Opportunity, len(ent.items))
		copy(out, ent.items)
		s.cacheMu.RUnlock()
		return out, ent.total, nil
	}
	s.cacheMu.RUnlock()

	var total int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM opportunities WHERE %s`, whereSQL)
	if err := s.queryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	const pageSize = 15
	page := f.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`SELECT %s FROM opportunities WHERE %s %s LIMIT ? OFFSET ?`,
		oppSelectCols, whereSQL, orderSQL)
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	list, total, err := s.execOppPageQuery(ctx, query, queryArgs, "", page, total)
	if err == nil {
		s.cacheMu.Lock()
		cp := make([]models.Opportunity, len(list))
		copy(cp, list)
		s.cache[cacheKey] = boardCacheEntry{items: cp, total: total, expiresAt: time.Now().Add(60 * time.Second)}
		s.cacheMu.Unlock()
	}
	return list, total, err
}

func (s *Store) execOppPageQuery(ctx context.Context, query string, queryArgs []any, q string, page, total int) ([]models.Opportunity, int, error) {
	rows, err := s.query(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if q != "" && page == 1 {
		_, _ = s.exec(ctx, `INSERT INTO search_logs (query, results_count) VALUES (?, ?)`, strings.ToLower(q), total)
	}
	return list, total, nil
}

// GetPublicOpportunityReadOnly returns a live opportunity without incrementing views_count (used for prefetching).
func (s *Store) GetPublicOpportunityReadOnly(ctx context.Context, id int64) (models.Opportunity, error) {
	row := s.queryRow(ctx, fmt.Sprintf(`SELECT %s FROM opportunities WHERE id = ? AND status = 'live'`, oppSelectCols), id)
	o, err := scanOpp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// GetPublicOpportunity returns a live opportunity and atomically increments its view count in one round-trip.
func (s *Store) GetPublicOpportunity(ctx context.Context, id int64) (models.Opportunity, error) {
	row := s.queryRow(ctx, fmt.Sprintf(`UPDATE opportunities SET views_count = views_count + 1 WHERE id = ? AND status = 'live' RETURNING %s`, oppSelectCols), id)
	o, err := scanOpp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, err
	}
	return o, nil
}

// IncrementClick records an apply click for external or direct-contact listings.
func (s *Store) IncrementClick(ctx context.Context, id int64) error {
	_, err := s.exec(ctx, `UPDATE opportunities SET clicks_count = clicks_count + 1 WHERE id = ? AND status = 'live'`, id)
	return err
}

// CreateOpportunity inserts a new listing, auto-flagging duplicates or suspicious links for coordinator review.
func (s *Store) CreateOpportunity(ctx context.Context, o *models.Opportunity) error {
	if o.PayType == "" {
		o.PayType = "free"
	}
	status := models.StatusPending
	flagReason := ""

	var dupCount int
	_ = s.queryRow(ctx, `
		SELECT COUNT(*) FROM opportunities
		WHERE LOWER(title) = LOWER(?) AND LOWER(organizer_name) = LOWER(?) AND status IN ('live','pending','flagged')
	`, o.Title, o.OrganizerName).Scan(&dupCount)
	if dupCount > 0 {
		status = models.StatusFlagged
		flagReason = "Auto-flagged: possible duplicate listing"
	} else {
		lowerURL := strings.ToLower(o.ExternalURL)
		if strings.Contains(lowerURL, "bit.ly/") || strings.Contains(lowerURL, "tinyurl.com/") || strings.Contains(lowerURL, "t.me/") {
			status = models.StatusFlagged
			flagReason = "Auto-flagged: shortened or unverified external link"
		}
	}

	if o.CategoryDetails == "" {
		o.CategoryDetails = "{}"
	}
	var id int64
	err := s.queryRow(ctx, `
		INSERT INTO opportunities (
			category, title, organizer_name, organizer_email, mode, location, eligibility, description,
			pay_type, pay_display, duration_or_shift, certificate_support, event_date, event_time,
			category_details, apply_mode, external_url, direct_contact, status, flag_reason, manage_token
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`,
		o.Category, o.Title, o.OrganizerName, o.OrganizerEmail, o.Mode, o.Location, o.Eligibility, o.Description,
		o.PayType, o.PayDisplay, o.DurationOrShift, o.CertificateSupport, o.EventDate, o.EventTime,
		o.CategoryDetails, o.ApplyMode, o.ExternalURL, o.DirectContact, status, flagReason, o.ManageToken,
	).Scan(&id)
	if err != nil {
		return err
	}
	o.ID = id
	o.Status = status
	o.FlagReason = flagReason
	return nil
}

// FlagOpportunity marks a live listing as flagged for coordinator review.
func (s *Store) FlagOpportunity(ctx context.Context, id int64, reason string) error {
	if reason == "" {
		reason = "Flagged by visitor for review"
	}
	res, err := s.exec(ctx, `UPDATE opportunities SET status = 'flagged', flag_reason = ? WHERE id = ? AND status = 'live'`, reason, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// CreateApplication stores a built-in Quick Apply submission and increments clicks_count.
func (s *Store) CreateApplication(ctx context.Context, app *models.Application) error {
	var status string
	err := s.queryRow(ctx, `SELECT status FROM opportunities WHERE id = ?`, app.OpportunityID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) || status != models.StatusLive {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	var id int64
	encName := security.EncryptPII(app.FullName, s.piiSecret)
	encContact := security.EncryptPII(app.Contact, s.piiSecret)
	encNote := security.EncryptPII(app.Note, s.piiSecret)
	err = s.queryRow(ctx, `
		INSERT INTO applications (opportunity_id, full_name, contact, education_level, availability, note)
		VALUES (?, ?, ?, ?, ?, ?)
		RETURNING id
	`, app.OpportunityID, encName, encContact, app.EducationLevel, app.Availability, encNote).Scan(&id)
	if err != nil {
		return err
	}
	app.ID = id
	_, _ = s.exec(ctx, `UPDATE opportunities SET clicks_count = clicks_count + 1 WHERE id = ?`, app.OpportunityID)
	return nil
}

// GetOpportunityByToken fetches an organizer's listing via their private manage_token.
func (s *Store) GetOpportunityByToken(ctx context.Context, token string) (models.Opportunity, error) {
	row := s.queryRow(ctx, fmt.Sprintf(`SELECT %s FROM opportunities WHERE manage_token = ? AND status != 'deleted'`, oppSelectCols), token)
	o, err := scanOpp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, err
	}
	_ = s.queryRow(ctx, `SELECT COUNT(*) FROM applications WHERE opportunity_id = ?`, o.ID).Scan(&o.ApplicationsCount)
	return o, nil
}

// ListManageLinksByEmail returns non-deleted listings for a given organizer email.
func (s *Store) ListManageLinksByEmail(ctx context.Context, email string) ([]models.Opportunity, error) {
	rows, err := s.query(ctx, fmt.Sprintf(`
		SELECT %s FROM opportunities
		WHERE LOWER(organizer_email) = LOWER(?) AND status NOT IN ('deleted', 'rejected')
		ORDER BY created_at DESC
	`, oppSelectCols), strings.TrimSpace(email))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

// ListApplicationsByToken returns applications strictly belonging to the token's listing.
func (s *Store) ListApplicationsByToken(ctx context.Context, token string) ([]models.Application, error) {
	rows, err := s.query(ctx, `
		SELECT a.id, a.opportunity_id, a.full_name, a.contact, a.education_level, a.availability, a.note, a.created_at
		FROM applications a
		JOIN opportunities o ON o.id = a.opportunity_id
		WHERE o.manage_token = ? AND o.status != 'deleted'
		ORDER BY a.created_at DESC, a.id DESC
	`, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var a models.Application
		if err := rows.Scan(&a.ID, &a.OpportunityID, &a.FullName, &a.Contact, &a.EducationLevel, &a.Availability, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.FullName = security.DecryptPII(a.FullName, s.piiSecret)
		a.Contact = security.DecryptPII(a.Contact, s.piiSecret)
		a.Note = security.DecryptPII(a.Note, s.piiSecret)
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// DeleteApplicationByToken deletes a single applicant only if owned by manage_token.
func (s *Store) DeleteApplicationByToken(ctx context.Context, token string, appID int64) error {
	res, err := s.exec(ctx, `
		DELETE FROM applications
		WHERE id = ? AND opportunity_id = (SELECT id FROM opportunities WHERE manage_token = ? AND status != 'deleted')
	`, appID, token)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// RenewOpportunity extends a listing by 30 days (up to 3 renewals).
func (s *Store) RenewOpportunity(ctx context.Context, token string) error {
	o, err := s.GetOpportunityByToken(ctx, token)
	if err != nil {
		return err
	}
	if o.RenewalsCount >= 3 {
		return ErrMaxRenewals
	}
	now := time.Now().UTC()
	exp := now.Add(30 * 24 * time.Hour)
	grace := exp.Add(48 * time.Hour)
	_, err = s.exec(ctx, `
		UPDATE opportunities
		SET status = 'live', renewals_count = renewals_count + 1, expires_at = ?, grace_until = ?, reminded_7d = 0, reminded_1d = 0
		WHERE manage_token = ?
	`, exp, grace, token)
	if err == nil {
		s.invalidateBoardCache()
	}
	return err
}

// CloseOpportunityByToken removes a listing from the public board immediately.
func (s *Store) CloseOpportunityByToken(ctx context.Context, token string) error {
	res, err := s.exec(ctx, `UPDATE opportunities SET status = 'closed' WHERE manage_token = ? AND status != 'deleted'`, token)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// UpdateOpportunityByToken allows a poster to edit basic details of their listing.
func (s *Store) UpdateOpportunityByToken(ctx context.Context, token string, title, location, eligibility, description, payDisplay string) error {
	res, err := s.exec(ctx, `
		UPDATE opportunities
		SET title = ?, location = ?, eligibility = ?, description = ?, pay_display = ?
		WHERE manage_token = ? AND status != 'deleted'
	`, title, location, eligibility, description, payDisplay, token)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// GetAdminModerationQueue returns pending and flagged listings (zero student PII).
func (s *Store) GetAdminModerationQueue(ctx context.Context) ([]models.Opportunity, error) {
	rows, err := s.query(ctx, fmt.Sprintf(`
		SELECT %s FROM opportunities
		WHERE status IN ('pending', 'flagged')
		ORDER BY created_at ASC, id ASC
	`, oppSelectCols))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range list {
		if org, err := s.GetOrganizerByEmail(ctx, list[i].OrganizerEmail); err == nil {
			list[i].OrganizerInfo = &org
		}
	}
	return list, nil
}

// IsVerifiedOrganizerEmail reports whether email belongs to a verified organizer.
func (s *Store) IsVerifiedOrganizerEmail(ctx context.Context, email string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false, nil
	}
	var verified bool
	err := s.queryRow(ctx, `SELECT verified FROM organizers WHERE LOWER(email) = ?`, email).Scan(&verified)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return verified, err
}

const orgSelectCols = `id, email, full_name, role_title, phone, organization, org_website, portal_token, verified, password_hash, setup_token_hash, setup_token_expires_at, created_at`

func scanOrganizer(s interface {
	Scan(dest ...any) error
}) (models.Organizer, error) {
	var org models.Organizer
	err := s.Scan(
		&org.ID, &org.Email, &org.FullName, &org.RoleTitle, &org.Phone,
		&org.Organization, &org.OrgWebsite, &org.PortalToken, &org.Verified,
		&org.PasswordHash, &org.SetupTokenHash, &org.SetupTokenExpiresAt, &org.CreatedAt,
	)
	return org, err
}

// GetOrganizerByEmail fetches an organizer profile by email.
func (s *Store) GetOrganizerByEmail(ctx context.Context, email string) (models.Organizer, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return models.Organizer{}, ErrNotFound
	}
	org, err := scanOrganizer(s.queryRow(ctx, `SELECT `+orgSelectCols+` FROM organizers WHERE LOWER(email) = ?`, email))
	if errors.Is(err, sql.ErrNoRows) {
		return org, ErrNotFound
	}
	return org, err
}

// UpsertOrganizer creates or updates an organizer profile while preserving existing non-empty fields.
func (s *Store) UpsertOrganizer(ctx context.Context, org *models.Organizer) error {
	email := strings.ToLower(strings.TrimSpace(org.Email))
	if email == "" {
		return errors.New("email required")
	}
	existing, err := s.GetOrganizerByEmail(ctx, email)
	if err == nil {
		if org.FullName == "" {
			org.FullName = existing.FullName
		}
		if org.RoleTitle == "" {
			org.RoleTitle = existing.RoleTitle
		}
		if org.Phone == "" {
			org.Phone = existing.Phone
		}
		if org.Organization == "" {
			org.Organization = existing.Organization
		}
		if org.OrgWebsite == "" {
			org.OrgWebsite = existing.OrgWebsite
		}
		org.ID = existing.ID
		org.PortalToken = existing.PortalToken
		org.Verified = existing.Verified
		_, err = s.exec(ctx, `
			UPDATE organizers
			SET full_name = ?, role_title = ?, phone = ?, organization = ?, org_website = ?
			WHERE id = ?
		`, org.FullName, org.RoleTitle, org.Phone, org.Organization, org.OrgWebsite, existing.ID)
		return err
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	return s.queryRow(ctx, `
		INSERT INTO organizers (email, full_name, role_title, phone, organization, org_website, portal_token, verified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`, email, org.FullName, org.RoleTitle, org.Phone, org.Organization, org.OrgWebsite, org.PortalToken, false).Scan(&org.ID)
}

// VerifyOrganizerByEmail marks an organizer as verified (or creates a verified row) and returns it.
func (s *Store) VerifyOrganizerByEmail(ctx context.Context, email, orgName, fallbackToken string) (models.Organizer, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	org, err := s.GetOrganizerByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		org = models.Organizer{
			Email:        email,
			Organization: orgName,
			PortalToken:  fallbackToken,
			Verified:     true,
		}
		err = s.queryRow(ctx, `
			INSERT INTO organizers (email, organization, portal_token, verified)
			VALUES (?, ?, ?, ?)
			RETURNING id
		`, email, orgName, fallbackToken, true).Scan(&org.ID)
		return org, err
	}
	if err != nil {
		return org, err
	}
	_, err = s.exec(ctx, `UPDATE organizers SET verified = ? WHERE id = ?`, true, org.ID)
	org.Verified = true
	return org, err
}

// SetOrganizerSetupToken stores a hashed one-time password setup/reset token for a coordinator.
func (s *Store) SetOrganizerSetupToken(ctx context.Context, email, tokenHash string, expiresAt time.Time) error {
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := s.exec(ctx, `
		UPDATE organizers
		SET setup_token_hash = ?, setup_token_expires_at = ?
		WHERE LOWER(email) = ?
	`, tokenHash, expiresAt.UTC(), email)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetOrganizerBySetupTokenHash looks up a coordinator by a hashed one-time setup/reset token.
func (s *Store) GetOrganizerBySetupTokenHash(ctx context.Context, tokenHash string) (models.Organizer, error) {
	if tokenHash == "" {
		return models.Organizer{}, ErrNotFound
	}
	org, err := scanOrganizer(s.queryRow(ctx, `SELECT `+orgSelectCols+` FROM organizers WHERE setup_token_hash = ?`, tokenHash))
	if errors.Is(err, sql.ErrNoRows) {
		return org, ErrNotFound
	}
	return org, err
}

// SetOrganizerPassword saves a bcrypt password hash and invalidates any one-time setup token.
func (s *Store) SetOrganizerPassword(ctx context.Context, orgID int64, passwordHash string) error {
	res, err := s.exec(ctx, `
		UPDATE organizers
		SET password_hash = ?, setup_token_hash = '', setup_token_expires_at = NULL
		WHERE id = ?
	`, passwordHash, orgID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetOrganizerByPortalToken loads a verified organizer and all of their listings with application counts.
func (s *Store) GetOrganizerByPortalToken(ctx context.Context, token string) (models.Organizer, []models.Opportunity, error) {
	org, err := scanOrganizer(s.queryRow(ctx, `SELECT `+orgSelectCols+` FROM organizers WHERE portal_token = ?`, token))
	if errors.Is(err, sql.ErrNoRows) {
		return org, nil, ErrNotFound
	}
	if err != nil {
		return org, nil, err
	}
	opps, err := s.listOpportunitiesByOrganizerEmail(ctx, org.Email)
	if err != nil {
		return org, nil, err
	}
	return org, opps, nil
}

// GetCoordinatorPortalByEmail loads a coordinator profile, their listings, and decrypted applications.
func (s *Store) GetCoordinatorPortalByEmail(ctx context.Context, email string) (models.Organizer, []models.Opportunity, []models.Application, error) {
	org, err := s.GetOrganizerByEmail(ctx, email)
	if err != nil {
		return org, nil, nil, err
	}
	opps, err := s.listOpportunitiesByOrganizerEmail(ctx, org.Email)
	if err != nil {
		return org, nil, nil, err
	}
	apps, err := s.ListApplicationsByOrganizerEmail(ctx, org.Email)
	if err != nil {
		return org, nil, nil, err
	}
	return org, opps, apps, nil
}

func (s *Store) listOpportunitiesByOrganizerEmail(ctx context.Context, email string) ([]models.Opportunity, error) {
	rows, err := s.query(ctx, fmt.Sprintf(`
		SELECT %s FROM opportunities
		WHERE LOWER(organizer_email) = ? AND status != 'deleted'
		ORDER BY created_at DESC, id DESC
	`, oppSelectCols), strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var opps []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, err
		}
		opps = append(opps, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range opps {
		_ = s.queryRow(ctx, `SELECT COUNT(*) FROM applications WHERE opportunity_id = ?`, opps[i].ID).Scan(&opps[i].ApplicationsCount)
	}
	return opps, nil
}

// ListApplicationsByOrganizerEmail returns decrypted Quick Apply submissions belonging to an organizer email.
func (s *Store) ListApplicationsByOrganizerEmail(ctx context.Context, email string) ([]models.Application, error) {
	rows, err := s.query(ctx, `
		SELECT a.id, a.opportunity_id, o.title, o.category, a.full_name, a.contact, a.education_level, a.availability, a.note, a.created_at
		FROM applications a
		JOIN opportunities o ON o.id = a.opportunity_id
		WHERE LOWER(o.organizer_email) = ? AND o.status != 'deleted'
		ORDER BY a.created_at DESC, a.id DESC
	`, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var a models.Application
		if err := rows.Scan(&a.ID, &a.OpportunityID, &a.ListingTitle, &a.ListingCategory, &a.FullName, &a.Contact, &a.EducationLevel, &a.Availability, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.FullName = security.DecryptPII(a.FullName, s.piiSecret)
		a.Contact = security.DecryptPII(a.Contact, s.piiSecret)
		a.Note = security.DecryptPII(a.Note, s.piiSecret)
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// ListApplicationsByPortalToken returns all decrypted Quick Apply submissions strictly belonging
// to the coordinator identified by portal_token, sorted newest-first.
func (s *Store) ListApplicationsByPortalToken(ctx context.Context, token string) ([]models.Application, error) {
	rows, err := s.query(ctx, `
		SELECT a.id, a.opportunity_id, o.title, o.category, a.full_name, a.contact, a.education_level, a.availability, a.note, a.created_at
		FROM applications a
		JOIN opportunities o ON o.id = a.opportunity_id
		JOIN organizers org ON LOWER(org.email) = LOWER(o.organizer_email)
		WHERE org.portal_token = ? AND o.status != 'deleted'
		ORDER BY a.created_at DESC, a.id DESC
	`, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var a models.Application
		if err := rows.Scan(&a.ID, &a.OpportunityID, &a.ListingTitle, &a.ListingCategory, &a.FullName, &a.Contact, &a.EducationLevel, &a.Availability, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.FullName = security.DecryptPII(a.FullName, s.piiSecret)
		a.Contact = security.DecryptPII(a.Contact, s.piiSecret)
		a.Note = security.DecryptPII(a.Note, s.piiSecret)
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// ApproveOpportunity approves a listing and sets its expiry window.
func (s *Store) ApproveOpportunity(ctx context.Context, id int64) (models.Opportunity, error) {
	row := s.queryRow(ctx, fmt.Sprintf(`SELECT %s FROM opportunities WHERE id = ?`, oppSelectCols), id)
	o, err := scanOpp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, err
	}

	now := time.Now().UTC()
	exp := now.Add(30 * 24 * time.Hour)
	if o.Category == models.CatEvents && o.EventDate != "" {
		if t, err := time.Parse("2006-01-02", o.EventDate); err == nil {
			exp = t.Add(24 * time.Hour)
		}
	}
	grace := exp.Add(48 * time.Hour)

	_, err = s.exec(ctx, `
		UPDATE opportunities
		SET status = 'live', flag_reason = '', approved_at = ?, expires_at = ?, grace_until = ?, reminded_7d = 0, reminded_1d = 0
		WHERE id = ?
	`, now, exp, grace, id)
	if err != nil {
		return o, err
	}
	o.Status = models.StatusLive
	o.ExpiresAt = &exp
	s.invalidateBoardCache()
	return o, nil
}

// RejectOpportunity marks a listing rejected with a reason and returns it.
func (s *Store) RejectOpportunity(ctx context.Context, id int64, reason string) (models.Opportunity, error) {
	row := s.queryRow(ctx, fmt.Sprintf(`SELECT %s FROM opportunities WHERE id = ?`, oppSelectCols), id)
	o, err := scanOpp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, err
	}
	if _, err := s.exec(ctx, `UPDATE opportunities SET status = 'rejected', rejection_reason = ? WHERE id = ?`, reason, id); err != nil {
		return o, err
	}
	o.Status = models.StatusRejected
	o.RejectionReason = reason
	s.invalidateBoardCache()
	return o, nil
}

// GetAdminListings returns filtered listings for admin oversight (zero student PII).
func (s *Store) GetAdminListings(ctx context.Context, statusFilter, query, category string) ([]models.Opportunity, error) {
	var where []string
	var args []any

	switch statusFilter {
	case "live", "grace", "rejected", "closed", "pending", "flagged":
		where = append(where, "status = ?")
		args = append(args, statusFilter)
	default:
		where = append(where, "status != 'deleted'")
	}
	if category != "" && category != "all" {
		where = append(where, "category = ?")
		args = append(args, category)
	}
	if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
		like := "%" + q + "%"
		where = append(where, "(LOWER(title) LIKE ? OR LOWER(organizer_name) LIKE ? OR LOWER(location) LIKE ?)")
		args = append(args, like, like, like)
	}

	sqlStr := fmt.Sprintf(`
		SELECT %s FROM opportunities
		WHERE %s
		ORDER BY COALESCE(approved_at, created_at) DESC, id DESC
		LIMIT 50
	`, oppSelectCols, strings.Join(where, " AND "))

	rows, err := s.query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

// GetAdminCoordinators returns coordinator profiles for admin access-recovery & oversight (zero student PII).
func (s *Store) GetAdminCoordinators(ctx context.Context, query string) ([]models.Organizer, error) {
	var where string
	var args []any
	if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
		like := "%" + q + "%"
		where = "WHERE LOWER(email) LIKE ? OR LOWER(organization) LIKE ? OR LOWER(full_name) LIKE ?"
		args = append(args, like, like, like)
	}
	rows, err := s.query(ctx, `SELECT `+orgSelectCols+` FROM organizers `+where+` ORDER BY created_at DESC, id DESC LIMIT 50`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Organizer
	for rows.Next() {
		org, err := scanOrganizer(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, org)
	}
	return list, rows.Err()
}

// AdminUpdateListing allows an admin to fix typos or update core listing fields.
func (s *Store) AdminUpdateListing(ctx context.Context, id int64, title, location, payDisplay, duration, description string) error {
	res, err := s.exec(ctx, `
		UPDATE opportunities
		SET title = ?, location = ?, pay_display = ?, duration_or_shift = ?, description = ?
		WHERE id = ? AND status != 'deleted'
	`, title, location, payDisplay, duration, description, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// GetAdminLiveListings returns currently live listings for coordinator oversight (zero student PII).
func (s *Store) GetAdminLiveListings(ctx context.Context) ([]models.Opportunity, error) {
	rows, err := s.query(ctx, fmt.Sprintf(`
		SELECT %s FROM opportunities
		WHERE status = 'live'
		ORDER BY COALESCE(approved_at, created_at) DESC, id DESC
		LIMIT 30
	`, oppSelectCols))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Opportunity
	for rows.Next() {
		o, err := scanOpp(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

// AdminCloseListing unpublishes a live listing from the public board.
func (s *Store) AdminCloseListing(ctx context.Context, id int64) error {
	res, err := s.exec(ctx, `UPDATE opportunities SET status = 'closed' WHERE id = ? AND status != 'deleted'`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	s.invalidateBoardCache()
	return nil
}

// GetAdminAnalytics computes aggregate, zero-PII metrics for the coordinator dashboard.
func (s *Store) GetAdminAnalytics(ctx context.Context) (models.AdminAnalytics, error) {
	var a models.AdminAnalytics

	_ = s.queryRow(ctx, `SELECT COUNT(*) FROM opportunities WHERE status = 'live'`).Scan(&a.ActiveListings)
	_ = s.queryRow(ctx, `SELECT COUNT(*) FROM opportunities WHERE status IN ('pending', 'flagged')`).Scan(&a.PendingApprovals)
	_ = s.queryRow(ctx, `SELECT COALESCE(SUM(views_count), 0), COALESCE(SUM(clicks_count), 0) FROM opportunities WHERE status != 'deleted'`).Scan(&a.TotalViews, &a.TotalAppsClicks)
	_ = s.queryRow(ctx, `SELECT COUNT(*) FROM opportunities WHERE status = 'live' AND expires_at IS NOT NULL AND expires_at <= ?`, time.Now().UTC().Add(7*24*time.Hour)).Scan(&a.ExpiringSoonCount)
	_ = s.queryRow(ctx, `SELECT COUNT(*) FROM opportunities WHERE status = 'grace'`).Scan(&a.GraceCount)

	catMeta := []struct {
		slug, label, barClass string
	}{
		{models.CatInternships, "Internships", "bg-light-primary"},
		{models.CatEmployment, "Jobs", "bg-light-primary-container"},
		{models.CatVocationalTraining, "Vocational", "bg-badge-local-ink"},
		{models.CatSkillDevelopment, "Skills", "bg-badge-tech-ink"},
		{models.CatEvents, "Events", "bg-badge-creative-ink"},
	}

	maxViews := 1
	temp := make([]models.CategoryMetric, 0, len(catMeta))
	for _, cm := range catMeta {
		var v, c int
		_ = s.queryRow(ctx, `SELECT COALESCE(SUM(views_count),0), COALESCE(SUM(clicks_count),0) FROM opportunities WHERE category = ? AND status != 'deleted'`, cm.slug).Scan(&v, &c)
		if v > maxViews {
			maxViews = v
		}
		temp = append(temp, models.CategoryMetric{
			Category: cm.slug,
			Label:    cm.label,
			Views:    v,
			Apps:     c,
			BarClass: cm.barClass,
		})
	}
	for i := range temp {
		pct := (temp[i].Views * 100) / maxViews
		if temp[i].Views > 0 && pct < 8 {
			pct = 8
		}
		temp[i].WidthPct = pct
	}
	a.ByCategory = temp

	topRows, err := s.query(ctx, `SELECT query, COUNT(*) AS cnt FROM search_logs WHERE results_count > 0 GROUP BY query ORDER BY cnt DESC LIMIT 5`)
	if err == nil {
		defer topRows.Close()
		for topRows.Next() {
			var km models.KeywordMetric
			if err := topRows.Scan(&km.Query, &km.Count); err == nil {
				a.TopKeywords = append(a.TopKeywords, km)
			}
		}
	}

	zeroRows, err := s.query(ctx, `SELECT query, COUNT(*) AS cnt FROM search_logs WHERE results_count = 0 GROUP BY query ORDER BY cnt DESC LIMIT 5`)
	if err == nil {
		defer zeroRows.Close()
		for zeroRows.Next() {
			var km models.KeywordMetric
			if err := zeroRows.Scan(&km.Query, &km.Count); err == nil {
				a.ZeroResults = append(a.ZeroResults, km)
			}
		}
	}

	return a, nil
}
