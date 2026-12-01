// Package ghdata fetches and projects public GitHub profile data and computes
// contribution calendar grids and streaks for the static build.
package ghdata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	DefaultAPI    = "https://api.github.com"
	Login         = "rustatian"
	Weeks         = 53
	DaysPerWk     = 7
	TotalCells    = Weeks * DaysPerWk
	RecentLogDays = 30
)

const contributionsQuery = `query ContribCal($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays {
            date
            contributionCount
            contributionLevel
          }
        }
      }
    }
  }
}`

// The values of the GitHub enum ContributionLevel mapped to 0..4 heatmap levels.
// https://docs.github.com/en/graphql/reference/users#enum-contributionlevel
var levels = map[string]int{
	"NONE":            0,
	"FIRST_QUARTILE":  1,
	"SECOND_QUARTILE": 2,
	"THIRD_QUARTILE":  3,
	"FOURTH_QUARTILE": 4,
}

// User holds only public contract fields. Pointers ensure missing or null fields fail decoding.
type User struct {
	Login       *string `json:"login"`
	PublicRepos *int    `json:"public_repos"`
	Followers   *int    `json:"followers"`
}

type Day struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
	Level int    `json:"level"`
}

type Contributions struct {
	TotalContributions int   `json:"totalContributions"`
	Days               []Day `json:"days"`
}

type Snapshot struct {
	User          User          `json:"user"`
	Contributions Contributions `json:"contributions"`
}

// GridCell represents one slot in the 53x7 row-major HTML grid.
type GridCell struct {
	Date  string
	Count int
	Level int
}

// CalendarView holds precomputed heatmap data ready for HTML templates.
type CalendarView struct {
	Login        string
	PublicRepos  int
	Followers    int
	Total        int
	TotalDisplay string
	Streak       int
	Months       []string
	Cells        []GridCell
	RecentDays   []Day
}

// Fetch queries GitHub and projects both responses, stripping owner-only fields.
func Fetch(client *http.Client, api, token string) (*Snapshot, error) {
	if token == "" {
		return nil, errors.New("GITHUB_TOKEN is empty")
	}
	userBody, err := call(client, http.MethodGet, api+"/users/"+Login, token, nil)
	if err != nil {
		return nil, err
	}
	u, err := ProjectUser(userBody)
	if err != nil {
		return nil, err
	}
	query, err := json.Marshal(map[string]any{
		"query":     contributionsQuery,
		"variables": map[string]string{"login": Login},
	})
	if err != nil {
		return nil, err
	}
	calBody, err := call(client, http.MethodPost, api+"/graphql", token, query)
	if err != nil {
		return nil, err
	}
	c, err := ProjectContributions(calBody)
	if err != nil {
		return nil, err
	}
	return &Snapshot{User: u, Contributions: c}, nil
}

func call(client *http.Client, method, url, token string, body []byte) ([]byte, error) {
	var payload io.Reader
	if body != nil {
		payload = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "rustatian.me-sitegen")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := fmt.Sprintf("%s %s: HTTP %d", method, req.URL.Path, resp.StatusCode)
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(b, &e) == nil && e.Message != "" {
			msg += ": " + e.Message
		}
		return nil, errors.New(msg)
	}
	return b, nil
}

// ProjectUser keeps only public contract fields so owner-token responses never leak private fields.
// https://docs.github.com/en/rest/users/users#get-a-user
func ProjectUser(body []byte) (User, error) {
	var u User
	if err := json.Unmarshal(body, &u); err != nil {
		return User{}, fmt.Errorf("decode user: %w", err)
	}
	if u.Login == nil || u.PublicRepos == nil || u.Followers == nil {
		return User{}, errors.New("user: a contract field is missing or null")
	}
	return u, nil
}

// ProjectContributions flattens calendar weeks into oldest-first days.
func ProjectContributions(body []byte) (Contributions, error) {
	var r struct {
		Data struct {
			User *struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						TotalContributions int `json:"totalContributions"`
						Weeks              []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int    `json:"contributionCount"`
								ContributionLevel string `json:"contributionLevel"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return Contributions{}, fmt.Errorf("decode calendar: %w", err)
	}
	if len(r.Errors) > 0 {
		msgs := make([]string, len(r.Errors))
		for i, e := range r.Errors {
			msgs[i] = e.Message
			if e.Type != "" {
				msgs[i] = e.Type + ": " + e.Message
			}
		}
		return Contributions{}, fmt.Errorf("graphql: %s", strings.Join(msgs, "; "))
	}
	if r.Data.User == nil {
		return Contributions{}, errors.New("graphql: user is null")
	}
	cal := r.Data.User.ContributionsCollection.ContributionCalendar
	if cal.TotalContributions < 0 {
		return Contributions{}, errors.New("negative totalContributions")
	}
	out := Contributions{TotalContributions: cal.TotalContributions, Days: []Day{}}
	for _, w := range cal.Weeks {
		for _, d := range w.ContributionDays {
			level, ok := levels[d.ContributionLevel]
			if !ok {
				return Contributions{}, fmt.Errorf("unknown contributionLevel %q on %s", d.ContributionLevel, d.Date)
			}
			if d.ContributionCount < 0 {
				return Contributions{}, fmt.Errorf("negative contributionCount on %s", d.Date)
			}
			out.Days = append(out.Days, Day{Date: d.Date, Count: d.ContributionCount, Level: level})
		}
	}
	return out, nil
}

// TrimPaddedDays drops malformed dates and future-padded days beyond UTC today + 1 day.
// One day of slack keeps eastward profile timezones (up to UTC+14).
func TrimPaddedDays(days []Day, now time.Time) []Day {
	utcToday := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	cutoff := utcToday.AddDate(0, 0, 1).Format("2006-01-02")
	out := make([]Day, 0, len(days))
	for _, d := range days {
		if _, err := parseISODate(d.Date); err != nil {
			continue
		}
		if d.Date <= cutoff {
			out = append(out, d)
		}
	}
	return out
}

// ComputeStreak counts consecutive active days ending at the latest non-pending day.
func ComputeStreak(days []Day, now time.Time) int {
	real := TrimPaddedDays(days, now)
	if len(real) == 0 {
		return 0
	}
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	i := len(real) - 1

	// Skip trailing zeros that are today or later (day not over yet).
	// A zero on a past day is a real break.
	for i >= 0 {
		if real[i].Count != 0 {
			break
		}
		t, err := parseISODate(real[i].Date)
		if err != nil || t.Before(today) {
			break
		}
		i--
	}

	if i < 0 {
		return 0
	}
	expected, err := parseISODate(real[i].Date)
	if err != nil {
		return 0
	}
	streak := 0
	for i >= 0 {
		if real[i].Count == 0 {
			break
		}
		t, err := parseISODate(real[i].Date)
		if err != nil || !t.Equal(expected) {
			break
		}
		streak++
		expected = expected.AddDate(0, 0, -1)
		i--
	}
	return streak
}

// BuildGrid maps oldest-first days onto the 53x7 row-major HTML grid and derives month labels.
func BuildGrid(days []Day, now time.Time) ([]GridCell, []string) {
	cells := make([]GridCell, TotalCells)
	months := make([]string, Weeks)

	real := TrimPaddedDays(days, now)
	if len(real) == 0 {
		return cells, months
	}
	anchor := real[len(real)-1]
	anchorTime, err := parseISODate(anchor.Date)
	if err != nil {
		return cells, months
	}
	anchorColMajor := (Weeks-1)*DaysPerWk + int(anchorTime.Weekday())

	for _, d := range real {
		dayTime, err := parseISODate(d.Date)
		if err != nil {
			continue
		}
		daysAgo := int(math.Round(anchorTime.Sub(dayTime).Hours() / 24))
		colMajor := anchorColMajor - daysAgo
		if colMajor < 0 || colMajor >= TotalCells {
			continue
		}
		row := colMajor % DaysPerWk
		col := colMajor / DaysPerWk
		cells[row*Weeks+col] = GridCell{
			Date:  d.Date,
			Count: d.Count,
			Level: d.Level,
		}
	}

	prevMonth := time.Month(0)
	lastLabeled := -4
	for w := range Weeks {
		var colDate string
		for r := range DaysPerWk {
			if c := cells[r*Weeks+w]; c.Date != "" {
				colDate = c.Date
				break
			}
		}
		if colDate == "" {
			continue
		}
		t, err := parseISODate(colDate)
		if err != nil {
			continue
		}
		if t.Month() != prevMonth {
			prevMonth = t.Month()
			if w-lastLabeled >= 3 {
				months[w] = t.Month().String()[:3]
				lastLabeled = w
			}
		}
	}

	return cells, months
}

// BuildView transforms a validated Snapshot into a render-ready CalendarView.
func BuildView(snap *Snapshot, now time.Time) *CalendarView {
	if snap == nil || snap.User.Login == nil || snap.User.PublicRepos == nil || snap.User.Followers == nil {
		return nil
	}
	cells, months := BuildGrid(snap.Contributions.Days, now)
	real := TrimPaddedDays(snap.Contributions.Days, now)
	start := max(0, len(real)-RecentLogDays)
	recent := slices.Clone(real[start:])
	slices.Reverse(recent)
	return &CalendarView{
		Login:        *snap.User.Login,
		PublicRepos:  *snap.User.PublicRepos,
		Followers:    *snap.User.Followers,
		Total:        snap.Contributions.TotalContributions,
		TotalDisplay: formatInt(snap.Contributions.TotalContributions),
		Streak:       ComputeStreak(snap.Contributions.Days, now),
		Months:       months,
		Cells:        cells,
		RecentDays:   recent,
	}
}

func parseISODate(s string) (time.Time, error) {
	if len(s) != 10 {
		return time.Time{}, errors.New("invalid ISO date")
	}
	return time.Parse("2006-01-02", s)
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
