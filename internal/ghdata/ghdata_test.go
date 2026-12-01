package ghdata

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const calendarFixture = `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":17,"weeks":[{"contributionDays":[{"date":"2026-04-12","contributionCount":0,"contributionLevel":"NONE"},{"date":"2026-04-13","contributionCount":1,"contributionLevel":"FIRST_QUARTILE"}]},{"contributionDays":[{"date":"2026-04-19","contributionCount":2,"contributionLevel":"SECOND_QUARTILE"},{"date":"2026-04-20","contributionCount":5,"contributionLevel":"THIRD_QUARTILE"},{"date":"2026-04-21","contributionCount":9,"contributionLevel":"FOURTH_QUARTILE"}]}]}}}}}`

func TestProjectUser(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		want    string
		wantErr string
	}{
		{name: "public schema keeps contract fields", body: `{"login":"rustatian","id":8040338,"public_repos":71,"followers":207,"following":1}`, want: `{"login":"rustatian","public_repos":71,"followers":207}`},
		{name: "private schema strips owner-only fields", body: `{"login":"rustatian","public_repos":42,"followers":100,"total_private_repos":34,"disk_usage":588668,"two_factor_authentication":true,"email":"private@example.com","plan":{"name":"free"}}`, want: `{"login":"rustatian","public_repos":42,"followers":100}`},
		{name: "zero counts are valid", body: `{"login":"rustatian","public_repos":0,"followers":0}`, want: `{"login":"rustatian","public_repos":0,"followers":0}`},
		{name: "missing field fails", body: `{"login":"rustatian","public_repos":71}`, wantErr: "missing"},
		{name: "null field fails", body: `{"login":"rustatian","public_repos":null,"followers":1}`, wantErr: "missing"},
		{name: "string count fails", body: `{"login":"rustatian","public_repos":"71","followers":1}`, wantErr: "decode user"},
		{name: "malformed JSON fails", body: `{"login":`, wantErr: "decode user"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ProjectUser([]byte(tc.body))
			checkJSON(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func TestProjectContributions(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		want    string
		wantErr string
	}{
		{name: "maps each level in order", body: calendarFixture, want: `{"totalContributions":17,"days":[{"date":"2026-04-12","count":0,"level":0},{"date":"2026-04-13","count":1,"level":1},{"date":"2026-04-19","count":2,"level":2},{"date":"2026-04-20","count":5,"level":3},{"date":"2026-04-21","count":9,"level":4}]}`},
		{name: "empty calendar returns empty day slice", body: `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":0,"weeks":[]}}}}}`, want: `{"totalContributions":0,"days":[]}`},
		{name: "GraphQL error with HTTP 200 fails", body: `{"errors":[{"type":"RATE_LIMITED","message":"API rate limit exceeded"}]}`, wantErr: "RATE_LIMITED: API rate limit exceeded"},
		{name: "GraphQL error alongside data fails", body: strings.Replace(calendarFixture, `{"data":`, `{"errors":[{"type":"FORBIDDEN","message":"partial failure"}],"data":`, 1), wantErr: "FORBIDDEN: partial failure"},
		{name: "null user fails", body: `{"data":{"user":null}}`, wantErr: "user is null"},
		{name: "unknown level fails", body: strings.Replace(calendarFixture, `"FOURTH_QUARTILE"`, `"FIFTH_QUARTILE"`, 1), wantErr: "FIFTH_QUARTILE"},
		{name: "negative count fails", body: strings.Replace(calendarFixture, `"contributionCount":1`, `"contributionCount":-1`, 1), wantErr: "negative"},
		{name: "negative total fails", body: strings.Replace(calendarFixture, `"totalContributions":17`, `"totalContributions":-1`, 1), wantErr: "negative"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ProjectContributions([]byte(tc.body))
			checkJSON(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func TestFetch(t *testing.T) {
	const userBody = `{"login":"rustatian","public_repos":71,"followers":207,"email":"private@example.com"}`
	const calendarBody = `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":3,"weeks":[{"contributionDays":[{"date":"2026-11-08","contributionCount":3,"contributionLevel":"SECOND_QUARTILE"}]}]}}}}}`

	type answer struct {
		status int
		body   string
	}
	cases := []struct {
		name         string
		token        string
		user         answer
		graphql      answer
		wantErr      string
		wantRequests int
	}{
		{name: "returns projected snapshot", token: "tok", user: answer{200, userBody}, graphql: answer{200, calendarBody}, wantRequests: 2},
		{name: "user error stops before GraphQL", token: "tok", user: answer{503, ""}, wantErr: "HTTP 503", wantRequests: 1},
		{name: "GraphQL HTTP error fails", token: "tok", user: answer{200, userBody}, graphql: answer{401, `{"message":"Bad credentials"}`}, wantErr: "Bad credentials", wantRequests: 2},
		{name: "empty token is rejected", token: "", wantErr: "GITHUB_TOKEN", wantRequests: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if got := r.Header.Get("Authorization"); got != "Bearer tok" {
					t.Errorf("Authorization = %q", got)
				}
				var a answer
				switch r.URL.Path {
				case "/users/rustatian":
					a = tc.user
				case "/graphql":
					a = tc.graphql
				default:
					t.Fatalf("unexpected path %s", r.URL.Path)
				}
				w.WriteHeader(a.status)
				_, _ = io.WriteString(w, a.body)
			}))
			defer srv.Close()

			snap, err := Fetch(srv.Client(), srv.URL, tc.token)
			if requests != tc.wantRequests {
				t.Errorf("requests = %d, want %d", requests, tc.wantRequests)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Fetch() err = %v", err)
			}
			if *snap.User.Login != "rustatian" || *snap.User.PublicRepos != 71 || snap.Contributions.TotalContributions != 3 {
				t.Errorf("unexpected snapshot: %+v", snap)
			}
		})
	}
}

func TestTrimPaddedDays(t *testing.T) {
	wed := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	lateUTC := time.Date(2026, 4, 15, 23, 30, 0, 0, time.UTC)

	cases := []struct {
		name string
		now  time.Time
		days []Day
		want []string
	}{
		{
			name: "drops days beyond UTC today plus one",
			now:  wed,
			days: []Day{{Date: "2026-04-14"}, {Date: "2026-04-15"}, {Date: "2026-04-16"}, {Date: "2026-04-17"}},
			want: []string{"2026-04-14", "2026-04-15", "2026-04-16"},
		},
		{
			name: "keeps eastward local date ahead of UTC",
			now:  lateUTC,
			days: []Day{{Date: "2026-04-15"}, {Date: "2026-04-16"}},
			want: []string{"2026-04-15", "2026-04-16"},
		},
		{
			name: "drops malformed dates",
			now:  wed,
			days: []Day{{Date: "2026-04-14"}, {Date: "bad-date"}, {Date: "2026-04-15"}},
			want: []string{"2026-04-14", "2026-04-15"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := TrimPaddedDays(tc.days, tc.now)
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d (%+v)", len(got), len(tc.want), got)
			}
			for i, wantDate := range tc.want {
				if got[i].Date != wantDate {
					t.Errorf("got[%d].Date = %q, want %q", i, got[i].Date, wantDate)
				}
			}
		})
	}
}

func TestComputeStreak(t *testing.T) {
	wed := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	makeDays := func(end time.Time, counts []int) []Day {
		out := make([]Day, len(counts))
		for i, c := range counts {
			d := end.AddDate(0, 0, -(len(counts) - 1 - i))
			out[i] = Day{Date: d.Format("2006-01-02"), Count: c}
		}
		return out
	}
	withPadding := func(counts []int, pad int) []Day {
		out := makeDays(wed, counts)
		for i := range pad {
			out = append(out, Day{Date: wed.AddDate(0, 0, i+1).Format("2006-01-02"), Count: 0})
		}
		return out
	}

	cases := []struct {
		name string
		days []Day
		want int
	}{
		{name: "empty slice returns 0", days: nil, want: 0},
		{name: "all zeros returns 0", days: makeDays(wed, []int{0, 0, 0}), want: 0},
		{name: "counts trailing active run", days: makeDays(wed, []int{1, 0, 2, 3, 1}), want: 3},
		{name: "keeps streak when today is pending zero", days: makeDays(wed, []int{0, 1, 2, 1, 0}), want: 3},
		{name: "breaks when today and yesterday are zero", days: makeDays(wed, []int{1, 2, 0, 0}), want: 0},
		{name: "ignores future-padded zeros", days: withPadding([]int{2, 3, 1}, 3), want: 3},
		{name: "ignores future padding with pending today", days: withPadding([]int{1, 1, 1, 0}, 4), want: 3},
		{name: "breaks on past zero in stale payload", days: makeDays(wed.AddDate(0, 0, -1), []int{1, 1, 0}), want: 0},
		{name: "counts active run in stale payload", days: makeDays(wed.AddDate(0, 0, -1), []int{0, 1, 1, 1}), want: 3},
		{
			name: "stops at missing calendar date gap",
			days: []Day{
				{Date: "2026-04-10", Count: 4},
				{Date: "2026-04-11", Count: 4},
				{Date: "2026-04-13", Count: 2},
				{Date: "2026-04-14", Count: 3},
				{Date: "2026-04-15", Count: 1},
			},
			want: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeStreak(tc.days, wed); got != tc.want {
				t.Errorf("ComputeStreak() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestBuildGrid(t *testing.T) {
	sat := time.Date(2026, 4, 18, 12, 0, 0, 0, time.UTC)
	wed := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	sun := time.Date(2026, 4, 12, 12, 0, 0, 0, time.UTC)

	type check struct {
		idx   int
		date  string
		count int
		level int
	}
	cases := []struct {
		name       string
		now        time.Time
		days       []Day
		wantFilled int
		checks     []check
	}{
		{name: "empty days gives 371 blank cells", now: sat, wantFilled: 0, checks: []check{{idx: 370}}},
		{name: "Saturday anchor lands at row 6 col 52", now: sat, days: []Day{{Date: "2026-04-18", Count: 5, Level: 4}}, wantFilled: 1, checks: []check{{idx: 370, date: "2026-04-18", count: 5, level: 4}}},
		{name: "Sunday anchor lands at row 0 col 52", now: sun, days: []Day{{Date: "2026-04-12", Count: 4, Level: 4}}, wantFilled: 1, checks: []check{{idx: 52, date: "2026-04-12", count: 4, level: 4}}},
		{
			name:       "wraps Saturday to Sunday across columns",
			now:        sun,
			days:       []Day{{Date: "2026-04-11", Count: 1, Level: 1}, {Date: "2026-04-12", Count: 2, Level: 2}},
			wantFilled: 2,
			checks:     []check{{idx: 369, date: "2026-04-11", count: 1, level: 1}, {idx: 52, date: "2026-04-12", count: 2, level: 2}},
		},
		{
			name:       "drops future-padded zeros and anchors on Wednesday",
			now:        wed,
			days:       []Day{{Date: "2026-04-14", Count: 1, Level: 1}, {Date: "2026-04-15", Count: 2, Level: 2}, {Date: "2026-04-16"}, {Date: "2026-04-17"}, {Date: "2026-04-18"}},
			wantFilled: 2,
			checks:     []check{{idx: 158, date: "2026-04-14", count: 1, level: 1}, {idx: 211, date: "2026-04-15", count: 2, level: 2}, {idx: 370}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cells, months := BuildGrid(tc.days, tc.now)
			if len(cells) != TotalCells || len(months) != Weeks {
				t.Fatalf("lengths = (%d, %d), want (%d, %d)", len(cells), len(months), TotalCells, Weeks)
			}
			filled := 0
			for _, c := range cells {
				if c.Level != 0 {
					filled++
				}
			}
			if filled != tc.wantFilled {
				t.Errorf("filled = %d, want %d", filled, tc.wantFilled)
			}
			for _, chk := range tc.checks {
				got := cells[chk.idx]
				if got.Date != chk.date || got.Count != chk.count || got.Level != chk.level {
					t.Errorf("cells[%d] = %+v, want {Date:%q Count:%d Level:%d}", chk.idx, got, chk.date, chk.count, chk.level)
				}
			}
		})
	}
}

func TestBuildViewRecentDays(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	makeDays := func(count int) []Day {
		out := make([]Day, count)
		for i := range count {
			d := now.AddDate(0, 0, -(count - 1 - i))
			out[i] = Day{Date: d.Format("2006-01-02"), Count: i + 1, Level: 2}
		}
		return out
	}

	cases := []struct {
		name          string
		snapshot      *Snapshot
		wantNil       bool
		wantRecentLen int
		wantFirstDate string
		wantLastDate  string
	}{
		{
			name:     "nil snapshot returns nil view",
			snapshot: nil,
			wantNil:  true,
		},
		{
			name: "orders recent days newest first and drops future padding",
			snapshot: &Snapshot{
				User: User{Login: new("rustatian"), PublicRepos: new(70), Followers: new(209)},
				Contributions: Contributions{
					TotalContributions: 17,
					Days: []Day{
						{Date: "2026-11-27", Count: 2, Level: 1},
						{Date: "2026-11-28", Count: 5, Level: 3},
						{Date: "2026-11-29", Count: 10, Level: 4},
						{Date: "2026-12-05", Count: 0, Level: 0},
					},
				},
			},
			wantRecentLen: 3,
			wantFirstDate: "2026-11-29",
			wantLastDate:  "2026-11-27",
		},
		{
			name: "caps recent days log at 30 entries",
			snapshot: &Snapshot{
				User: User{Login: new("rustatian"), PublicRepos: new(70), Followers: new(209)},
				Contributions: Contributions{
					TotalContributions: 900,
					Days:               makeDays(45),
				},
			},
			wantRecentLen: 30,
			wantFirstDate: "2026-11-29",
			wantLastDate:  "2026-10-31",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildView(tc.snapshot, now)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("BuildView() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("BuildView() = nil, want non-nil")
			}
			if len(got.RecentDays) != tc.wantRecentLen {
				t.Fatalf("len(RecentDays) = %d, want %d", len(got.RecentDays), tc.wantRecentLen)
			}
			if tc.wantRecentLen > 0 {
				if got.RecentDays[0].Date != tc.wantFirstDate {
					t.Errorf("RecentDays[0].Date = %q, want %q", got.RecentDays[0].Date, tc.wantFirstDate)
				}
				if got.RecentDays[len(got.RecentDays)-1].Date != tc.wantLastDate {
					t.Errorf("RecentDays[last].Date = %q, want %q", got.RecentDays[len(got.RecentDays)-1].Date, tc.wantLastDate)
				}
			}
		})
	}
}

func checkJSON(t *testing.T, v any, err error, want, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("err = %v, want substring %q", err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	got, marshalErr := json.Marshal(v)
	if marshalErr != nil {
		t.Fatalf("marshal: %v", marshalErr)
	}
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
