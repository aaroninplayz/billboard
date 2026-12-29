package models

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Category constants matching the 5 locked opportunity types.
const (
	CatSkillDevelopment   = "skill-development"
	CatVocationalTraining = "vocational-training"
	CatInternships        = "internships"
	CatEmployment         = "employment"
	CatEvents             = "events"
)

// Status constants for listing lifecycle and moderation.
const (
	StatusPending  = "pending"
	StatusLive     = "live"
	StatusFlagged  = "flagged"
	StatusRejected = "rejected"
	StatusClosed   = "closed"
	StatusGrace    = "grace"
	StatusDeleted  = "deleted"
)

// ApplyMode constants for the 3-mode apply system.
const (
	ApplyQuick    = "quick"
	ApplyDirect   = "direct"
	ApplyExternal = "external"
)

// Opportunity represents a single listing on The Billboard.
type Opportunity struct {
	ID                 int64
	Category           string
	Title              string
	OrganizerName      string
	OrganizerEmail     string // Private: never rendered on public or admin pages.
	Mode               string // online | in-person | hybrid
	Location           string
	Eligibility        string
	Description        string
	PayType            string // free | paid | stipend
	PayDisplay         string
	DurationOrShift    string
	CertificateSupport string
	EventDate          string // YYYY-MM-DD
	EventTime          string
	CategoryDetails    string // JSON map of category-specific Q&A
	ApplyMode          string // quick | direct | external
	ExternalURL        string
	DirectContact      string
	Status             string
	FlagReason         string
	RejectionReason    string
	ManageToken        string
	RenewalsCount      int
	ViewsCount         int
	ClicksCount        int
	Reminded7d         bool
	Reminded1d         bool
	CreatedAt          time.Time
	ApprovedAt         *time.Time
	ExpiresAt          *time.Time
	GraceUntil         *time.Time

	// Computed presentation fields
	ApplicationsCount int
	OrganizerInfo     *Organizer
}

// Organizer represents a verified or pending community poster profile.
type Organizer struct {
	ID           int64
	Email        string
	FullName     string
	RoleTitle    string
	Phone        string
	Organization string
	OrgWebsite   string
	PortalToken  string
	Verified     bool
	CreatedAt    time.Time
}

// DetailPair is a labeled category-specific attribute for rendering in templates.
type DetailPair struct {
	Label string
	Value string
}

var detailLabels = map[string]string{
	"skill_level":       "Skill Level",
	"batch_size":        "Batch Size",
	"prerequisites":     "Prerequisites",
	"tools_needed":      "Tools / Laptop Needed",
	"hands_on_split":    "Practical vs Theory",
	"equipment":         "Equipment Provided",
	"placement_tieups":  "Placement Tie-Ups",
	"openings":          "Open Positions",
	"weekly_hours":      "Weekly Hours",
	"mentorship":        "Mentorship",
	"selection_process": "Selection Steps",
	"ppo_chance":        "PPO Opportunity",
	"work_days":         "Work Days",
	"min_qualification": "Min Qualification",
	"interview_mode":    "Interview Process",
	"benefits":          "Benefits & Perks",
	"event_type":        "Event Format",
	"capacity":          "Seats / Capacity",
	"speakers_orgs":     "Speakers / Companies",
	"what_to_bring":     "What to Bring",
	"rsvp_deadline":     "Registration Deadline",
}

// DetailPairs parses CategoryDetails JSON into ordered human-readable label/value pairs.
func (o Opportunity) DetailPairs() []DetailPair {
	raw := strings.TrimSpace(o.CategoryDetails)
	if raw == "" || raw == "{}" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k, v := range m {
		if strings.TrimSpace(v) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	out := make([]DetailPair, 0, len(keys))
	for _, k := range keys {
		lbl := detailLabels[k]
		if lbl == "" {
			lbl = strings.ReplaceAll(k, "_", " ")
		}
		out = append(out, DetailPair{Label: lbl, Value: m[k]})
	}
	return out
}

// CategoryLabel returns a human-readable label for a category slug.
func (o Opportunity) CategoryLabel() string {
	switch o.Category {
	case CatSkillDevelopment:
		return "Skills"
	case CatVocationalTraining:
		return "Vocational"
	case CatInternships:
		return "Internships"
	case CatEmployment:
		return "Jobs"
	case CatEvents:
		return "Events"
	default:
		return o.Category
	}
}

// BadgeClasses returns high-contrast Tailwind badge classes for all 5 categories.
func (o Opportunity) BadgeClasses() string {
	switch o.Category {
	case CatSkillDevelopment:
		return "bg-badge-tech-bg text-badge-tech-ink"
	case CatVocationalTraining:
		return "bg-badge-local-bg text-badge-local-ink"
	case CatInternships:
		return "bg-badge-civic-bg text-badge-civic-ink"
	case CatEmployment:
		return "bg-badge-jobs-bg text-badge-jobs-ink"
	case CatEvents:
		return "bg-badge-creative-bg text-badge-creative-ink"
	default:
		return "bg-badge-civic-bg text-badge-civic-ink"
	}
}

// ModeLabel returns a formatted attendance mode label.
func (o Opportunity) ModeLabel() string {
	switch o.Mode {
	case "online":
		return "Online"
	case "in-person":
		return "In-Person"
	case "hybrid":
		return "Hybrid"
	default:
		return o.Mode
	}
}

// DeadlineLabel returns a concise, human-friendly expiry or event date string.
func (o Opportunity) DeadlineLabel() string {
	if o.Category == CatEvents && o.EventDate != "" {
		if t, err := time.Parse("2006-01-02", o.EventDate); err == nil {
			return "Event: " + t.Format("Mon, 02 Jan")
		}
		return "Event: " + o.EventDate
	}
	if o.ExpiresAt == nil {
		return "Open"
	}
	days := int(time.Until(*o.ExpiresAt).Hours() / 24)
	if days < 0 {
		return "Expired"
	}
	if days == 0 {
		return "Closes today"
	}
	if days == 1 {
		return "Closes tomorrow"
	}
	if days <= 10 {
		return fmt.Sprintf("Closes in %d days", days)
	}
	return "Closes " + o.ExpiresAt.Format("02 Jan")
}

var phoneRegex = regexp.MustCompile(`\+?[\d][\d\s\-()]{8,16}\d`)

func extractPhoneDigits(s string) string {
	m := phoneRegex.FindString(s)
	if m == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range m {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if len(digits) == 10 {
		return "91" + digits
	}
	if len(digits) >= 10 {
		return digits
	}
	return ""
}

// WhatsAppURL returns a pre-filled wa.me link if DirectContact contains a phone/WhatsApp number.
func (o Opportunity) WhatsAppURL() string {
	if !strings.Contains(strings.ToLower(o.DirectContact), "whatsapp") && extractPhoneDigits(o.DirectContact) == "" {
		return ""
	}
	digits := extractPhoneDigits(o.DirectContact)
	if digits == "" {
		return ""
	}
	msg := fmt.Sprintf("Hi, I saw your %q listing on The Billboard and would like to know more.", o.Title)
	return "https://wa.me/" + digits + "?text=" + url.QueryEscape(msg)
}

// PhoneHref returns a safe tel: URI if DirectContact contains a phone number.
func (o Opportunity) PhoneHref() template.URL {
	digits := extractPhoneDigits(o.DirectContact)
	if digits == "" {
		return ""
	}
	return template.URL("tel:+" + digits)
}

// Application represents a student's built-in Quick Apply submission.
// Strictly visible only to the listing's poster via ManageToken.
type Application struct {
	ID             int64
	OpportunityID  int64
	FullName       string
	Contact        string
	EducationLevel string
	Availability   string
	Note           string
	CreatedAt      time.Time
}

// OpportunityFilter holds query parameters for public board filtering.
type OpportunityFilter struct {
	Query    string
	Category string
	Mode     string
	PayType  string
	Location string
	Page     int
}

// CategoryMetric holds aggregate views and applications per category.
type CategoryMetric struct {
	Category string
	Label    string
	Views    int
	Apps     int
	WidthPct int
	BarClass string
}

// KeywordMetric holds aggregate search keyword counts.
type KeywordMetric struct {
	Query string
	Count int
}

// AdminAnalytics holds zero-PII aggregate metrics for coordinators.
type AdminAnalytics struct {
	ActiveListings    int
	PendingApprovals  int
	TotalViews        int
	TotalAppsClicks   int
	ExpiringSoonCount int
	GraceCount        int
	ByCategory        []CategoryMetric
	TopKeywords       []KeywordMetric
	ZeroResults       []KeywordMetric
}
