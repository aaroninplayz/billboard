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

// Organizer represents a verified or pending community coordinator profile.
type Organizer struct {
	ID                  int64
	Email               string
	FullName            string
	RoleTitle           string
	Phone               string
	Organization        string
	OrgWebsite          string
	PortalToken         string
	Verified            bool
	PasswordHash        string
	SetupTokenHash      string
	SetupTokenExpiresAt *time.Time
	CreatedAt           time.Time
}

// HasPassword reports whether the coordinator has set up a login password.
func (o Organizer) HasPassword() bool {
	return o.PasswordHash != ""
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
	"exact_address":     "Exact Address",
	"maps_url":          "Google Maps",
	"online_platform":   "Platform",
	"meeting_link":      "Meeting Link",
	"weeks":             "Duration (Weeks)",
	"days_of_week":      "Days",
	"start_date":        "Start Date",
	"end_date":          "End Date",
	"timings":             "Timings",
	"office_days":         "In-Office Days",
	"role_type":           "Role Type",
	"employment_type":     "Employment Type",
	"exam_flexible":       "Exam Flexibility",
	"part_time_friendly":  "Part-Time Friendly",
	"laptop_provided":     "Laptop / Equipment",
	"immediate_joining":   "Joining",
	"pf_esi":              "PF / ESI Benefits",
	"paid_training":       "Paid Training",
	"allowance":           "Allowances",
	"docs_required":       "Documents to Bring",
	"fast_track":          "Hiring Speed",
	"walkin_allowed":      "Walk-In Allowed",
	"refreshments":        "Refreshments",
	"spot_offers":         "On-Spot Offers / Prizes",
	"hands_on_split":      "Practical vs Theory",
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
	regOnly := strings.EqualFold(m["link_registered_only"], "yes")
	venueRegOnly := strings.EqualFold(m["venue_registered_only"], "yes")
	keys := make([]string, 0, len(m))
	for k, v := range m {
		if k == "custom_form" || k == "link_registered_only" || k == "venue_registered_only" {
			continue
		}
		if k == "meeting_link" && regOnly {
			continue
		}
		if (k == "exact_address" || k == "maps_url") && venueRegOnly {
			continue
		}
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
	if regOnly {
		out = append(out, DetailPair{Label: "Meeting Link", Value: "Shared privately after registration"})
	}
	if venueRegOnly {
		out = append(out, DetailPair{Label: "Exact Address & Map", Value: "Shared privately after registration"})
	}
	return out
}

// PrivateAccessPairs returns gated venue/meeting details unlocked after a student registers.
func (o Opportunity) PrivateAccessPairs() []DetailPair {
	raw := strings.TrimSpace(o.CategoryDetails)
	if raw == "" || raw == "{}" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil
	}
	var out []DetailPair
	if strings.EqualFold(m["venue_registered_only"], "yes") {
		if v := strings.TrimSpace(m["exact_address"]); v != "" {
			out = append(out, DetailPair{Label: "Exact Address", Value: v})
		}
		if v := strings.TrimSpace(m["maps_url"]); v != "" {
			out = append(out, DetailPair{Label: "Google Maps", Value: v})
		}
	}
	if strings.EqualFold(m["link_registered_only"], "yes") {
		if v := strings.TrimSpace(m["online_platform"]); v != "" {
			out = append(out, DetailPair{Label: "Platform", Value: v})
		}
		if v := strings.TrimSpace(m["meeting_link"]); v != "" {
			out = append(out, DetailPair{Label: "Meeting Link", Value: v})
		}
	}
	return out
}

// CustomQuestion represents an organizer-defined question in Quick Apply or Direct WhatsApp Apply.
type CustomQuestion struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Type     string   `json:"type"` // short | long | number | choice
	Options  []string `json:"options"`
	Multi    bool     `json:"multi"`
	Required bool     `json:"required"`
}

// CustomQuestions parses the organizer's custom form builder questions from CategoryDetails.
func (o Opportunity) CustomQuestions() []CustomQuestion {
	raw := strings.TrimSpace(o.CategoryDetails)
	if raw == "" || raw == "{}" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil
	}
	cf := strings.TrimSpace(m["custom_form"])
	if cf == "" || cf == "[]" {
		return nil
	}
	var qs []CustomQuestion
	if err := json.Unmarshal([]byte(cf), &qs); err != nil {
		return nil
	}
	return qs
}

// WhatsAppDigits returns normalized digits for building wa.me links.
func (o Opportunity) WhatsAppDigits() string {
	return extractPhoneDigits(o.DirectContact)
}

// TargetExpiryDate returns the organizer-specified end/event date (YYYY-MM-DD) if present.
func (o Opportunity) TargetExpiryDate() (time.Time, bool) {
	candidates := []string{}
	raw := strings.TrimSpace(o.CategoryDetails)
	if raw != "" && raw != "{}" {
		var m map[string]string
		if err := json.Unmarshal([]byte(raw), &m); err == nil {
			if v := strings.TrimSpace(m["end_date"]); v != "" {
				candidates = append(candidates, v)
			}
			if v := strings.TrimSpace(m["start_date"]); v != "" {
				candidates = append(candidates, v)
			}
		}
	}
	if strings.TrimSpace(o.EventDate) != "" {
		candidates = append(candidates, strings.TrimSpace(o.EventDate))
	}
	for _, c := range candidates {
		if t, err := time.Parse("2006-01-02", c); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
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
	ID              int64
	OpportunityID   int64
	ListingTitle    string
	ListingCategory string
	FullName        string
	Contact         string
	EducationLevel  string
	Availability    string
	Note            string
	CreatedAt       time.Time
}

// AnswerPair represents a single Question -> Answer entry from a custom Quick Apply form.
type AnswerPair struct {
	Question string
	Answer   string
}

// ParsedAnswers splits Note lines ("Question: Answer") into structured pairs.
func (a Application) ParsedAnswers() []AnswerPair {
	raw := strings.TrimSpace(a.Note)
	if raw == "" {
		return nil
	}
	lines := strings.Split(raw, "\n")
	var out []AnswerPair
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 {
			q := strings.TrimSpace(line[:idx])
			ans := strings.TrimSpace(line[idx+1:])
			out = append(out, AnswerPair{Question: q, Answer: ans})
		} else if len(out) > 0 {
			out[len(out)-1].Answer += "\n" + line
		} else {
			out = append(out, AnswerPair{Question: "Note", Answer: line})
		}
	}
	return out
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

// CategoryMetric holds aggregate listings, views, clicks, and quick-apply counts per category.
type CategoryMetric struct {
	Category           string
	Label              string
	ListingsCount      int
	Views              int
	Clicks             int
	QuickApplies       int
	Apps               int // Clicks + QuickApplies
	ConversionRate     string
	WidthPct           int
	EngagementWidthPct int
	BarClass           string
}

// TopListingMetric holds zero-PII aggregate performance for a top-performing listing.
type TopListingMetric struct {
	ID            int64
	Title         string
	CategoryLabel string
	OrganizerName string
	Views         int
	Engagement    int
	Conversion    string
}

// KeywordMetric holds aggregate search keyword counts.
type KeywordMetric struct {
	Category      string
	CategoryLabel string
	Query         string
	Count         int
}

// AdminCoordinatorSummary holds a coordinator profile with zero-PII listing counts and their listings.
type AdminCoordinatorSummary struct {
	Organizer
	TotalListings   int
	ActiveListings  int
	PendingListings int
	Listings        []Opportunity
}

// AdminAnalytics holds zero-PII aggregate metrics for admins.
type AdminAnalytics struct {
	ActiveListings       int
	PendingApprovals     int
	TotalViews           int
	TotalClicks          int
	TotalQuickApplies    int
	TotalAppsClicks      int
	OverallConversion    string
	ExpiringSoonCount    int
	GraceCount           int
	ByCategory           []CategoryMetric
	TopListings          []TopListingMetric
	TopKeywords          []KeywordMetric
	ZeroResults          []KeywordMetric
	Kind                 string
}
