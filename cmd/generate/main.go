package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type LangStat struct {
	Name string
	Pct  int
}

type WeekStat struct {
	Date  string
	Count int
	Days  []int
}

type RepoPush struct {
	Name     string
	Lang     string
	Desc     string
	PushedAt string
}

type DayEntry struct {
	Date  string
	Count int
}

type Stats struct {
	Repos         int
	Contributions int
	PublicCommits int
	TotalStars    int
	TotalPRs      int
	TotalIssues   int
	TotalReviews  int
	Languages     []LangStat
	RecentWeeks   []WeekStat
	RecentPushes  []RepoPush
	AllDays       []DayEntry
}

type Theme struct {
	Bone   string
	Ink    string
	Accent string
	Muted  string
	Dim    string
	Rule   string
	Ghost  string
	NodeBg string
	CoreBg string
	Heat0  string
	Heat1  string
	Heat2  string
	Heat3  string
	Heat4  string
}

const monoFont = `ui-monospace, "SFMono-Regular", "SF Mono", Menlo, Consolas, "Liberation Mono", monospace`

var defaultStats = Stats{
	Repos:         18,
	Contributions: 551,
	PublicCommits: 95,
	TotalStars:    12,
	TotalPRs:      28,
	TotalIssues:   14,
	TotalReviews:  19,
	Languages: []LangStat{
		{Name: "JavaScript", Pct: 38},
		{Name: "TypeScript", Pct: 31},
		{Name: "Java", Pct: 15},
		{Name: "Python", Pct: 8},
		{Name: "HTML / CSS", Pct: 8},
	},
	RecentWeeks: []WeekStat{
		{Date: "2025-12-07", Count: 7, Days: []int{1, 0, 2, 1, 2, 1, 0}},
		{Date: "2026-01-25", Count: 11, Days: []int{2, 1, 3, 2, 1, 2, 0}},
		{Date: "2026-02-22", Count: 35, Days: []int{5, 6, 4, 8, 5, 4, 3}},
		{Date: "2026-03-08", Count: 11, Days: []int{2, 2, 1, 3, 1, 2, 0}},
		{Date: "2026-04-12", Count: 8, Days: []int{1, 1, 2, 1, 2, 1, 0}},
		{Date: "2026-05-03", Count: 4, Days: []int{0, 1, 1, 1, 1, 0, 0}},
		{Date: "2026-06-28", Count: 45, Days: []int{6, 7, 8, 6, 9, 5, 4}},
		{Date: "2026-07-26", Count: 41, Days: []int{5, 6, 7, 5, 8, 6, 4}},
		{Date: "2026-08-02", Count: 58, Days: []int{8, 9, 10, 7, 11, 8, 5}},
		{Date: "2026-09-06", Count: 89, Days: []int{12, 14, 15, 11, 16, 12, 9}},
		{Date: "2026-10-11", Count: 1, Days: []int{0, 0, 1, 0, 0, 0, 0}},
		{Date: "2026-11-29", Count: 149, Days: []int{20, 24, 22, 19, 28, 21, 15}},
	},
	RecentPushes: []RepoPush{
		{Name: "udysharma", Lang: "Go", Desc: "Self-updating monochrome GitHub profile generator in Go", PushedAt: "2026-12-10"},
		{Name: "DentSAM", Lang: "Python", Desc: "Deep-learning dental radiography AI with YOLO11 & FastAPI", PushedAt: "2026-12-08"},
		{Name: "MediBook", Lang: "TypeScript", Desc: "Multi-role clinical scheduling & practice SaaS", PushedAt: "2026-12-05"},
		{Name: "Converso", Lang: "TypeScript", Desc: "Real-time bidirectional AI voice tutor platform", PushedAt: "2026-12-01"},
	},
}

var themes = map[string]Theme{
	"dark": {
		Bone:   "#DDDDDD",
		Ink:    "#FFFFFF",
		Accent: "#AAAAAA",
		Muted:  "#777777",
		Dim:    "#666666",
		Rule:   "#444444",
		Ghost:  "#2A2A2A",
		NodeBg: "#0D1117",
		CoreBg: "#161B22",
		Heat0:  "#161B22",
		Heat1:  "#0E4429",
		Heat2:  "#006D32",
		Heat3:  "#26A641",
		Heat4:  "#39D353",
	},
	"light": {
		Bone:   "#333333",
		Ink:    "#000000",
		Accent: "#555555",
		Muted:  "#777777",
		Dim:    "#999999",
		Rule:   "#C0C0C0",
		Ghost:  "#DCDCDC",
		NodeBg: "#FFFFFF",
		CoreBg: "#F4F4F4",
		Heat0:  "#EBEDF0",
		Heat1:  "#9BE9A8",
		Heat2:  "#40C463",
		Heat3:  "#30A14E",
		Heat4:  "#216E39",
	},
}

func esc(s string) string {
	return html.EscapeString(s)
}

func truncate(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max-3]) + "..."
}

func fetchLiveStats() Stats {
	token := os.Getenv("GITHUB_TOKEN")
	login := os.Getenv("GITHUB_REPOSITORY_OWNER")
	if login == "" {
		login = "Udysharma"
	}
	if token == "" {
		return defaultStats
	}

	const gql = `query($login: String!) {
		user(login: $login) {
			contributionsCollection {
				totalCommitContributions
				totalPullRequestContributions
				totalIssueContributions
				totalPullRequestReviewContributions
				contributionCalendar {
					totalContributions
					weeks {
						contributionDays {
							date
							contributionCount
						}
					}
				}
			}
			repositories(first: 100, ownerAffiliations: OWNER, orderBy: {field: PUSHED_AT, direction: DESC}) {
				totalCount
				nodes {
					name
					description
					pushedAt
					isPrivate
					stargazerCount
					primaryLanguage { name }
				}
			}
		}
	}`

	payload, err := json.Marshal(map[string]any{
		"query":     gql,
		"variables": map[string]string{"login": login},
	})
	if err != nil {
		return defaultStats
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/graphql", bytes.NewReader(payload))
	if err != nil {
		return defaultStats
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "udysharma-profile-generator-go")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return defaultStats
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return defaultStats
	}

	var parsed struct {
		Data struct {
			User *struct {
				ContributionsCollection struct {
					TotalCommitContributions            int `json:"totalCommitContributions"`
					TotalPullRequestContributions       int `json:"totalPullRequestContributions"`
					TotalIssueContributions             int `json:"totalIssueContributions"`
					TotalPullRequestReviewContributions int `json:"totalPullRequestReviewContributions"`
					ContributionCalendar                struct {
						TotalContributions int `json:"totalContributions"`
						Weeks              []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int    `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
				Repositories struct {
					TotalCount int `json:"totalCount"`
					Nodes      []struct {
						Name            string `json:"name"`
						Description     string `json:"description"`
						PushedAt        string `json:"pushedAt"`
						IsPrivate       bool   `json:"isPrivate"`
						StargazerCount  int    `json:"stargazerCount"`
						PrimaryLanguage *struct {
							Name string `json:"name"`
						} `json:"primaryLanguage"`
					} `json:"nodes"`
				} `json:"repositories"`
			} `json:"user"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || parsed.Data.User == nil {
		return defaultStats
	}

	user := parsed.Data.User
	counts := make(map[string]int)
	var pushes []RepoPush
	totalStars := 0
	for _, repo := range user.Repositories.Nodes {
		totalStars += repo.StargazerCount
		lang := ""
		if repo.PrimaryLanguage != nil && repo.PrimaryLanguage.Name != "" {
			lang = repo.PrimaryLanguage.Name
			counts[lang]++
		}
		if !repo.IsPrivate && len(pushes) < 4 {
			dateStr := repo.PushedAt
			if len(dateStr) >= 10 {
				dateStr = dateStr[:10]
			}
			desc := repo.Description
			if strings.TrimSpace(desc) == "" {
				desc = "Active engineering repository"
			}
			if lang == "" {
				lang = "Markdown"
			}
			pushes = append(pushes, RepoPush{
				Name:     repo.Name,
				Lang:     lang,
				Desc:     desc,
				PushedAt: dateStr,
			})
		}
	}
	if len(pushes) == 0 {
		pushes = defaultStats.RecentPushes
	}

	type kv struct {
		name string
		n    int
	}
	pairs := make([]kv, 0, len(counts))
	for k, v := range counts {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].n != pairs[j].n {
			return pairs[i].n > pairs[j].n
		}
		return pairs[i].name < pairs[j].name
	})
	if len(pairs) > 5 {
		pairs = pairs[:5]
	}

	totalLangRepos := 0
	for _, p := range pairs {
		totalLangRepos += p.n
	}
	if totalLangRepos == 0 {
		totalLangRepos = 1
	}

	languages := defaultStats.Languages
	if len(pairs) > 0 {
		languages = make([]LangStat, 0, len(pairs))
		for _, p := range pairs {
			name := p.name
			if name == "HTML" {
				name = "HTML / CSS"
			}
			pct := int(math.Round(float64(p.n) / float64(totalLangRepos) * 100))
			if pct < 1 {
				pct = 1
			}
			languages = append(languages, LangStat{Name: name, Pct: pct})
		}
	}

	var recentWeeks []WeekStat
	var allDays []DayEntry
	for _, w := range user.ContributionsCollection.ContributionCalendar.Weeks {
		date := ""
		if len(w.ContributionDays) > 0 {
			date = w.ContributionDays[0].Date
		}
		sum := 0
		days := make([]int, len(w.ContributionDays))
		for i, d := range w.ContributionDays {
			sum += d.ContributionCount
			days[i] = d.ContributionCount
			allDays = append(allDays, DayEntry{Date: d.Date, Count: d.ContributionCount})
		}
		recentWeeks = append(recentWeeks, WeekStat{Date: date, Count: sum, Days: days})
	}
	if len(recentWeeks) == 0 {
		recentWeeks = defaultStats.RecentWeeks
	}

	return Stats{
		Repos:         user.Repositories.TotalCount,
		Contributions: user.ContributionsCollection.ContributionCalendar.TotalContributions,
		PublicCommits: user.ContributionsCollection.TotalCommitContributions,
		TotalStars:    totalStars,
		TotalPRs:      user.ContributionsCollection.TotalPullRequestContributions,
		TotalIssues:   user.ContributionsCollection.TotalIssueContributions,
		TotalReviews:  user.ContributionsCollection.TotalPullRequestReviewContributions,
		Languages:     languages,
		RecentWeeks:   recentWeeks,
		RecentPushes:  pushes,
		AllDays:       allDays,
	}
}

func sectionDivider(num, title, slug string, t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 92" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Section %s &#8212; %s">
  <style>
    .mono { font-family: %s; }
    .draw { stroke: %s; stroke-width: 1; stroke-dasharray: 760; stroke-dashoffset: 760; animation: d 1.3s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes d { to { stroke-dashoffset: 0; } }
    .fade { opacity: 0; animation: f .6s ease forwards; }
    @keyframes f { to { opacity: 1; } }
    @media (prefers-reduced-motion: reduce) { .draw,.fade { animation: none; } .draw { stroke-dashoffset: 0; } .fade { opacity: 1; } }
  </style>
  <g class="fade">
    <text class="mono" x="48" y="68" font-size="52" font-weight="700" fill="%s">%s</text>
    <text class="mono" x="132" y="56" font-size="14" font-weight="700" fill="%s" letter-spacing="6">%s</text>
    <text class="mono" x="952" y="56" font-size="11" fill="%s" letter-spacing="2" text-anchor="end">%s</text>
  </g>
  <line class="draw" x1="296" y1="51" x2="790" y2="51"/>
</svg>`, num, esc(title), monoFont, t.Rule, t.Ghost, num, t.Accent, esc(title), t.Muted, esc(slug))
}

func headerSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 400" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Uday Sharma &#8212; Full Stack and AI Developer">
  <style>
    .mono { font-family: %s; }
    .draw { stroke-dasharray: 1000; stroke-dashoffset: 1000; animation: draw 1.4s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .rise { opacity: 0; animation: rise .9s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(12px); } to { opacity:1; transform:translateY(0); } }
    .fade { opacity: 0; animation: fade .7s ease forwards; }
    @keyframes fade { to { opacity: 1; } }
    .a1{animation-delay:.2s} .a2{animation-delay:.5s} .a3{animation-delay:.9s} .a4{animation-delay:1.2s} .a5{animation-delay:1.4s} .a6{animation-delay:1.7s}
    @media (prefers-reduced-motion: reduce) {
      .draw,.rise,.fade { animation: none; }
      .draw{stroke-dashoffset:0} .rise,.fade{opacity:1}
    }
  </style>

  <line class="draw a1" x1="48" y1="58" x2="952" y2="58" stroke="%s" stroke-width="1"/>
  <g class="fade a1">
    <text class="mono" fill="%s" x="48" y="44" font-size="11" letter-spacing="3.5">PORTFOLIO &#8212; INDEX N&#176; 001</text>
    <text class="mono" fill="%s" x="952" y="44" font-size="11" letter-spacing="3.5" text-anchor="end">INDIA (IST) &#8212; 28.67&#176; N</text>
  </g>

  <g class="rise a2">
    <text fill="%s" class="mono" x="46" y="176" font-size="72" letter-spacing="-2">Uday Sharma</text>
  </g>
  <g class="fade a3">
    <text fill="%s" class="mono" x="48" y="214" font-size="19">Full-Stack &amp; AI Systems Builder &#8212; India.</text>
  </g>

  <g class="fade a4">
    <text fill="%s" class="mono" x="48" y="274" font-size="12.5" letter-spacing="1">focus  &#9656;</text>
    <text fill="%s" class="mono" x="128" y="274" font-size="12.5" letter-spacing="1">Go &#183; full-stack web &#183; medical AI &amp; computer vision &#183; AWS cloud</text>
  </g>
  <g class="fade a5">
    <text fill="%s" class="mono" x="48" y="300" font-size="12.5" letter-spacing="1">open to SDE roles &#183; AI/ML engineering &#183; freelance &#183; collaboration</text>
  </g>

  <line class="draw a5" x1="48" y1="342" x2="952" y2="342" stroke="%s" stroke-width="1"/>
  <g class="fade a6">
    <text fill="%s" class="mono" x="48" y="374" font-size="11.5" letter-spacing="3">GO &amp; FULL-STACK</text>
    <text fill="%s" class="mono" x="268" y="374" font-size="11.5">&#183;</text>
    <text fill="%s" class="mono" x="294" y="374" font-size="11.5" letter-spacing="3">AI &amp; DEEP LEARNING</text>
    <text fill="%s" class="mono" x="514" y="374" font-size="11.5">&#183;</text>
    <text fill="%s" class="mono" x="540" y="374" font-size="11.5" letter-spacing="3">4x AWS CERTIFIED</text>
    <text fill="%s" class="mono" x="952" y="374" font-size="11.5" letter-spacing="3" text-anchor="end">KIET &#8212; B.TECH CSE</text>
  </g>
</svg>`, monoFont, t.Rule, t.Muted, t.Muted, t.Bone, t.Muted, t.Dim, t.Accent, t.Dim, t.Rule, t.Muted, t.Accent, t.Muted, t.Accent, t.Muted, t.Muted)
}

func whoamiSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 236" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="whoami &#8212; bio, focus, status, credentials">
  <style>
    .mono { font-family: %s; }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(8px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.1s} .a2{animation-delay:.2s} .a3{animation-delay:.35s} .a4{animation-delay:.5s} .a5{animation-delay:.65s} .a6{animation-delay:.8s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <text class="mono rise a1" x="48" y="32" font-size="16" fill="%s">computer science undergraduate at KIET Group of Institutions, India.</text>
  <text class="mono rise a2" x="48" y="60" font-size="16" fill="%s">building across the full stack &#8212; Go &#183; TypeScript &#183; React &#183; Next.js &#183; FastAPI &#183; AWS.</text>
  <text class="mono rise a3" x="48" y="88" font-size="15" fill="%s">drawn to systems where clean interface craft meets applied machine learning and cloud reliability.</text>

  <line class="rise a4" x1="48" y1="116" x2="952" y2="116" stroke="%s" stroke-width="1" opacity=".5"/>

  <text class="mono rise a4" x="48"  y="148" font-size="11" fill="%s" letter-spacing="2.5">FOCUS</text>
  <text class="mono rise a4" x="154" y="148" font-size="15" fill="%s">Go Backend Systems &#183; Full-Stack Web &#183; Medical Vision AI &#183; AWS Cloud</text>

  <text class="mono rise a5" x="48"  y="182" font-size="11" fill="%s" letter-spacing="2.5">STATUS</text>
  <text class="mono rise a5" x="154" y="182" font-size="15" fill="%s">open to SDE / AI-ML roles &#183; internships &#183; freelance &#183; collaboration</text>

  <text class="mono rise a6" x="48"  y="216" font-size="11" fill="%s" letter-spacing="2.5">CERTS</text>
  <text class="mono rise a6" x="154" y="216" font-size="15" fill="%s">4x AWS Certified (ML Engineer &amp; CloudOps Assoc.) &#183; NASSCOM Cloud Engineering</text>
</svg>`, monoFont, t.Bone, t.Bone, t.Muted, t.Rule, t.Muted, t.Bone, t.Muted, t.Accent, t.Muted, t.Bone)
}

func ecosystemSvg(t Theme) string {
	type ecoNode struct {
		x, y, w, h         int
		title, sub, delay string
	}
	nodes := []ecoNode{
		{75, 138, 180, 54, "DentSAM", "YOLO11 dental X-Ray", "p1"},
		{30, 268, 180, 54, "Resumind", "AI ATS resume scorer", "p2"},
		{85, 388, 180, 54, "Echo AI", "Gemini streaming chat", "p3"},
		{300, 76, 180, 54, "MediBook", "multi-role clinic SaaS", "p4"},
		{545, 83, 180, 54, "Converso", "real-time voice AI", "p5"},
		{755, 158, 180, 54, "MediCare", "React Native mobile", "p6"},
		{760, 293, 180, 54, "3D Portfolio", "Three.js + live stats API", "p7"},
		{270, 438, 180, 54, "U-Cab", "ride dispatch & maps", "p8"},
		{630, 393, 180, 54, "4x AWS Cloud", "MLA · CloudOps · AI · CLF", "p9"},
		{100, 554, 180, 54, "Go · FastAPI", "Gin · Node · Spring Boot", "p10"},
		{410, 525, 180, 54, "Postgres · Drizzle", "Supabase · MongoDB", "p11"},
		{720, 554, 180, 54, "Docker · CI/CD", "GitHub Actions · Linux", "p12"},
	}

	type wire struct {
		x1, y1, x2, y2 int
		cls            string
	}
	wires := []wire{
		{419, 252, 244, 192, "w1"},
		{405, 284, 210, 291, "w2"},
		{433, 308, 240, 388, "w3"},
		{483, 252, 407, 130, "w4"},
		{522, 252, 614, 137, "w5"},
		{595, 254, 755, 194, "w6"},
		{595, 288, 760, 314, "w7"},
		{467, 308, 380, 438, "w8"},
		{556, 308, 668, 393, "w9"},
		{352, 492, 224, 554, "w7"},
		{500, 308, 500, 525, "w8"},
		{720, 447, 795, 554, "w9"},
	}

	var cutouts strings.Builder
	var nodeCards strings.Builder
	for _, n := range nodes {
		fmt.Fprintf(&cutouts, `<rect x="%d" y="%d" width="%d" height="%d" fill="black"/>`+"\n      ", n.x, n.y, n.w, n.h)
		fmt.Fprintf(&nodeCards, `<g class="pop %s">
      <rect class="node" x="%d" y="%d" width="%d" height="%d" rx="2"/>
      <text class="mono" x="%d" y="%d" font-size="12.5" font-weight="700" fill="%s" text-anchor="middle">%s</text>
      <text class="mono" x="%d" y="%d" font-size="10" fill="%s" text-anchor="middle">%s</text>
    </g>`+"\n    ",
			n.delay, n.x, n.y, n.w, n.h, n.x+n.w/2, n.y+23, t.Bone, esc(n.title), n.x+n.w/2, n.y+40, t.Muted, esc(n.sub))
	}

	var wireLines strings.Builder
	for _, w := range wires {
		fmt.Fprintf(&wireLines, `<line class="wire %s" x1="%d" y1="%d" x2="%d" y2="%d"/>
    <line class="flow" x1="%d" y1="%d" x2="%d" y2="%d"/>`+"\n    ",
			w.cls, w.x1, w.y1, w.x2, w.y2, w.x1, w.y1, w.x2, w.y2)
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 680" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="System map: AI tools, SaaS apps, mobile, cloud infrastructure from one engineering pipeline">
  <style>
    .mono { font-family: %s; }
    .node { fill: %s; stroke: %s; stroke-width: 1; }
    .nodeC { fill: %s; stroke: %s; stroke-width: 1.2; }
    .wire { stroke: %s; stroke-width: 1; stroke-dasharray: 500; stroke-dashoffset: 500; animation: draw 1.6s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .w1{animation-delay:.2s}.w2{animation-delay:.32s}.w3{animation-delay:.44s}.w4{animation-delay:.56s}.w5{animation-delay:.68s}.w6{animation-delay:.8s}.w7{animation-delay:.92s}.w8{animation-delay:1.04s}.w9{animation-delay:1.16s}
    .flow { stroke: %s; stroke-width: 1; opacity: .28; stroke-dasharray: 3 9; animation: march 1.4s linear infinite; }
    @keyframes march { to { stroke-dashoffset: -12; } }
    .pop { opacity: 0; animation: pop .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes pop { from{opacity:0;transform:translateY(10px)} to{opacity:1;transform:translateY(0)} }
    .p0{animation-delay:.1s}.p1{animation-delay:.9s}.p2{animation-delay:1.0s}.p3{animation-delay:1.1s}.p4{animation-delay:1.2s}.p5{animation-delay:1.3s}.p6{animation-delay:1.4s}.p7{animation-delay:1.5s}.p8{animation-delay:1.6s}.p9{animation-delay:1.7s}.p10{animation-delay:1.9s}.p11{animation-delay:2.0s}.p12{animation-delay:2.1s}
    .core { animation: breathe 3.2s ease-in-out infinite; }
    @keyframes breathe { 0%%,100%%{opacity:1} 50%%{opacity:.58} }
    @media (prefers-reduced-motion: reduce) {
      .wire,.flow,.pop,.core { animation: none; }
      .wire{stroke-dashoffset:0} .pop{opacity:1} .flow{opacity:.15}
    }
  </style>

  <defs>
    <mask id="node-cutouts" maskUnits="userSpaceOnUse" x="0" y="0" width="1000" height="680">
      <rect x="0" y="0" width="1000" height="680" fill="white"/>
      <rect x="405" y="252" width="190" height="56" fill="black"/>
      %s
    </mask>
  </defs>

  <line x1="48" y1="40" x2="952" y2="40" stroke="%s" stroke-width="1"/>
  <text fill="%s" class="mono" x="48" y="28" font-size="11" letter-spacing="3.5">SYSTEM MAP &#8212; EVERYTHING FROM ONE PIPELINE</text>
  <text fill="%s" class="mono" x="952" y="28" font-size="11" letter-spacing="3.5" text-anchor="end">FIG. 01</text>

  <g mask="url(#node-cutouts)">
    %s
  </g>

  <g class="pop p0">
    <rect class="nodeC core" x="405" y="252" width="190" height="56" rx="2"/>
    <text class="mono" x="500" y="276" font-size="13" font-weight="700" fill="%s" text-anchor="middle" letter-spacing="1.5">UDAY SHARMA</text>
    <text class="mono" x="500" y="294" font-size="10" fill="%s" text-anchor="middle">go &#183; full stack &#183; AI &#183; AWS</text>
  </g>

  %s

  <line x1="48" y1="642" x2="952" y2="642" stroke="%s" stroke-width="1"/>
  <text fill="%s" class="mono" x="48" y="662" font-size="10" letter-spacing="2">AI &amp; COMPUTER VISION &#183; HEALTHCARE &amp; VOICE SAAS &#183; MOBILE &amp; WEBGL &#183; GO &amp; CLOUD</text>
  <text fill="%s" class="mono" x="952" y="662" font-size="10" letter-spacing="2" text-anchor="end">12 MODULES</text>
</svg>`,
		monoFont, t.NodeBg, t.Rule, t.CoreBg, t.Bone, t.Rule, t.Muted,
		strings.TrimSpace(cutouts.String()),
		t.Rule, t.Muted, t.Muted,
		strings.TrimSpace(wireLines.String()),
		t.Ink, t.Accent,
		strings.TrimSpace(nodeCards.String()),
		t.Rule, t.Dim, t.Muted)
}

func projectsSvg(t Theme) string {
	type project struct {
		num, name, l1, l2, meta string
	}
	items := []project{
		{"01", "DENTSAM", "Deep-learning dental radiography assistant detecting caries, periapical lesions, and jaw pathologies", "using YOLO11 models with FastAPI inference pipelines and automated downloadable diagnostic PDF reports.", "REACT · TYPESCRIPT · FASTAPI · PYTORCH · YOLO11 · DOCKER"},
		{"02", "MEDIBOOK", "Full-stack clinical appointment and practice SaaS supporting patient onboarding, doctor schedules,", "real-time booking status workflows, and unified administrative control backed by PostgreSQL.", "NEXT.JS · TYPESCRIPT · POSTGRESQL · DRIZZLE ORM · TAILWIND"},
		{"03", "CONVERSO", "Adaptive AI learning companion platform where users configure custom voice tutors and conduct", "low-latency bidirectional audio conversations with persistent session transcripts and billing.", "NEXT.JS · SUPABASE · CLERK · VAPI VOICE · TAILWIND"},
		{"04", "MEDICARE", "Cross-platform mobile healthcare companion built for booking consultations, managing prescriptions,", "and syncing doctor-patient updates cleanly on iOS and Android via Expo and Appwrite.", "REACT NATIVE · EXPO · TYPESCRIPT · APPWRITE · NATIVEWIND"},
		{"05", "3D INTERACTIVE PORTFOLIO", "Interactive WebGL experience featuring a playable night-highway supercar with steering physics,", "smooth camera transitions, and a custom serverless Vercel API for live GitHub activity heatmaps.", "REACT · THREE.JS · VITE · VERCEL FUNCTIONS · FRAMER MOTION"},
		{"06", "RESUMIND", "AI-powered ATS compatibility analyzer that parses resumes against target role descriptions,", "scores keyword coverage, highlights structural gaps, and tracks iterations in client state.", "REACT · ZUSTAND · TAILWIND · JAVASCRIPT · ATS SCORING"},
		{"07", "ECHO AI", "Streaming conversational assistant powered by Gemini 1.5 supporting anonymous trial threads,", "Clerk authentication, markdown code rendering, and persistent Supabase conversation history.", "NEXT.JS · GEMINI API · SUPABASE · CLERK · STREAMING"},
		{"08", "U-CAB", "End-to-end ride booking and dispatch web application implementing live route distance lookup,", "captain/rider workflows, real-time ride confirmation, and modular REST backend services.", "REACT · NODE.JS · EXPRESS · MONGODB · GOOGLE MAPS"},
	}

	const rowH = 110
	totalH := 30 + len(items)*rowH

	var rows strings.Builder
	for idx, p := range items {
		y := 20 + idx*rowH
		delay := fmt.Sprintf("%.2f", 0.05*float64(idx+1))
		fmt.Fprintf(&rows, `<g class="row" style="animation-delay:%ss" transform="translate(0 %d)">
      <text class="title" x="48" y="24">%s / %s</text>
      <text class="copy" x="48" y="49">%s</text>
      <text class="copy" x="48" y="68">%s</text>
      <text class="meta" x="48" y="87">%s</text>
      <line class="rule" x1="48" y1="104" x2="952" y2="104"/>
    </g>`+"\n    ",
			delay, y, p.num, esc(p.name), esc(p.l1), esc(p.l2), esc(p.meta))
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 %d" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Eight projects by Uday Sharma">
  <style>
    .mono { font-family: %s; }
    .row { opacity: 0; animation: reveal .55s cubic-bezier(.2,.7,.2,1) forwards; }
    .rule { stroke: %s; stroke-width: 1; }
    .title { fill: %s; font-size: 17px; font-weight: 700; letter-spacing: .8px; }
    .copy { fill: %s; font-size: 12px; }
    .meta { fill: %s; font-size: 11px; letter-spacing: .4px; }
    @keyframes reveal { from { opacity:0; } to { opacity:1; } }
    @media (prefers-reduced-motion:reduce) { .row { animation: none; opacity: 1; } }
  </style>
  <g class="mono">
    %s
  </g>
</svg>`, totalH, monoFont, t.Rule, t.Ink, t.Bone, t.Muted, strings.TrimSpace(rows.String()))
}

func telemetrySvg(t Theme, stats Stats) string {
	langs := stats.Languages
	if len(langs) > 5 {
		langs = langs[:5]
	}
	maxPct := 1
	for _, l := range langs {
		if l.Pct > maxPct {
			maxPct = l.Pct
		}
	}

	var langRows strings.Builder
	for i, l := range langs {
		y := 114 + i*42
		barW := int(math.Round(float64(l.Pct) / float64(maxPct) * 228))
		if barW < 24 {
			barW = 24
		}
		fill := t.Bone
		if i == 0 {
			fill = t.Accent
		}
		fmt.Fprintf(&langRows, `<text fill="%s" x="48" y="%d">%s</text> <rect class="bar g%d" x="48" y="%d" width="%d" height="6" fill="%s"/><text fill="%s" x="%d" y="%d" font-size="10">%d%%</text>`+"\n    ",
			t.Bone, y, esc(strings.ToLower(l.Name)), i+1, y+8, barW, fill, t.Muted, 58+barW, y+15, l.Pct)
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 340" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Animated development telemetry">
  <style>
    .mono { font-family: %s; }
    .bar { transform: scaleX(0); transform-origin: 48px center; animation: grow 1s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes grow { to { transform: scaleX(1); } }
    .g1{animation-delay:.2s}.g2{animation-delay:.35s}.g3{animation-delay:.5s}.g4{animation-delay:.65s}.g5{animation-delay:.8s}
    .spark { stroke-dasharray: 420; stroke-dashoffset: 420; animation: draw 1.6s cubic-bezier(.6,0,.2,1) .4s forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .dot { opacity: 0; animation: pop .4s ease forwards; }
    .d1{animation-delay:.7s}.d2{animation-delay:.9s}.d3{animation-delay:1.1s}.d4{animation-delay:1.3s}.d5{animation-delay:1.5s}.d6{animation-delay:1.7s}
    @keyframes pop { to { opacity: 1; } }
    .ping { animation: ping 2.2s ease-out infinite; transform-origin: 622px 112px; }
    @keyframes ping { 0%%{transform:scale(.4);opacity:.9} 100%%{transform:scale(2.8);opacity:0} }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from{opacity:0;transform:translateY(8px)} to{opacity:1;transform:translateY(0)} }
    .n1{animation-delay:.3s}.n2{animation-delay:.5s}.n3{animation-delay:.7s}.n4{animation-delay:.9s}
    @media (prefers-reduced-motion: reduce) {
      .bar,.spark,.dot,.ping,.rise { animation: none; }
      .bar{transform:scaleX(1)} .spark{stroke-dashoffset:0} .dot,.rise{opacity:1} .ping{opacity:0}
    }
  </style>

  <line x1="48" y1="40" x2="952" y2="40" stroke="%s"/>
  <text fill="%s" class="mono" x="48" y="28" font-size="11" letter-spacing="3.5">TELEMETRY &#8212; WHAT THE HANDS ARE DOING</text>
  <text fill="%s" class="mono" x="952" y="28" font-size="11" letter-spacing="3.5" text-anchor="end">FIG. 02</text>
  <line x1="360" y1="64" x2="360" y2="306" stroke="%s" opacity=".4"/>
  <line x1="688" y1="64" x2="688" y2="306" stroke="%s" opacity=".4"/>

  <text fill="%s" class="mono" x="48" y="78" font-size="10" letter-spacing="2.5">LANGUAGE DISTRIBUTION &#183; REPOS</text>
  <g class="mono" font-size="11">
    %s
  </g>

  <text fill="%s" class="mono" x="392" y="78" font-size="10" letter-spacing="2.5">SHIPPING VELOCITY &#183; 2024 &#8211; 2026</text>
  <g>
    <line x1="392" y1="252" x2="656" y2="252" stroke="%s"/>
    <polyline class="spark" points="392,240 440,230 488,212 536,184 584,148 622,112 656,92" stroke="%s" stroke-width="1.5" fill="none"/>
    <circle class="dot d1" cx="440" cy="230" r="2.5" fill="%s"/>
    <circle class="dot d2" cx="488" cy="212" r="2.5" fill="%s"/>
    <circle class="dot d3" cx="536" cy="184" r="2.5" fill="%s"/>
    <circle class="dot d4" cx="584" cy="148" r="2.5" fill="%s"/>
    <circle class="ping" cx="622" cy="112" r="4" stroke="%s" fill="none"/>
    <circle class="dot d5" cx="622" cy="112" r="3" fill="%s"/>
    <text fill="%s" class="mono" x="392" y="272" font-size="9.5" letter-spacing="1.5">'24</text>
    <text fill="%s" class="mono" x="524" y="272" font-size="9.5" letter-spacing="1.5">'25</text>
    <text fill="%s" class="mono" x="640" y="272" font-size="9.5" letter-spacing="1.5">'26</text>
    <text fill="%s" class="mono dot d6" x="392" y="300" font-size="10" letter-spacing="1.5">trend &#8212; <tspan fill="%s">accelerating</tspan></text>
  </g>

  <g>
    <g class="rise n1"><text fill="%s" class="mono" x="714" y="118" font-size="38">%d</text><text fill="%s" class="mono" x="794" y="112" font-size="10" letter-spacing="2.2">REPOSITORIES</text></g>
    <g class="rise n2"><text fill="%s" class="mono" x="714" y="178" font-size="38">15+</text><text fill="%s" class="mono" x="794" y="172" font-size="10" letter-spacing="2.2">PROJECTS SHIPPED</text></g>
    <g class="rise n3"><text fill="%s" class="mono" x="714" y="238" font-size="38">4x</text><text fill="%s" class="mono" x="794" y="232" font-size="10" letter-spacing="2.2">AWS CERTIFIED</text></g>
    <g class="rise n4"><text fill="%s" class="mono" x="712" y="298" font-size="38">%d</text><text fill="%s" class="mono" x="794" y="292" font-size="10" letter-spacing="2.2">YEAR CONTRIBUTIONS</text></g>
  </g>
</svg>`,
		monoFont,
		t.Rule, t.Muted, t.Muted, t.Rule, t.Rule,
		t.Dim, strings.TrimSpace(langRows.String()),
		t.Dim, t.Rule, t.Accent,
		t.Bone, t.Bone, t.Bone, t.Bone, t.Accent, t.Accent,
		t.Dim, t.Dim, t.Dim, t.Muted, t.Accent,
		t.Bone, stats.Repos, t.Muted,
		t.Bone, t.Muted,
		t.Bone, t.Muted,
		t.Accent, stats.Contributions, t.Muted)
}

func formatIntComma(n int) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 || len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

func dayWord(n int) string {
	if n == 1 {
		return "DAY"
	}
	return "DAYS"
}

func isDarkTheme(t Theme) bool {
	return strings.EqualFold(t.NodeBg, "#0D1117")
}

func githubStatsSvg(t Theme, stats Stats) string {
	dark := isDarkTheme(t)
	cardBg, trackBg, border, titleCol, labelCol, valCol := "#0D1117", "#161B22", "#30363D", "#F0F6FC", "#8B949E", "#E6EDF3"
	green, blue, amber := "#39D353", "#58A6FF", "#F59E0B"
	langColors := []string{"#F59E0B", "#58A6FF", "#39D353", "#A371F7", "#F778BA"}
	if !dark {
		cardBg, trackBg, border, titleCol, labelCol, valCol = "#FFFFFF", "#F6F8FA", "#D0D7DE", "#1F2328", "#656D76", "#1F2328"
		green, blue, amber = "#1A7F37", "#0969DA", "#B45309"
		langColors = []string{"#B45309", "#0969DA", "#1A7F37", "#8250DF", "#BF3989"}
	}

	langs := stats.Languages
	if len(langs) > 5 {
		langs = langs[:5]
	}
	var langBars strings.Builder
	for i, l := range langs {
		y := 112 + i*38
		pct := l.Pct
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		w := int(math.Round(float64(pct) / 100.0 * 240.0))
		if w < 18 && pct > 0 {
			w = 18
		}
		if w > 240 {
			w = 240
		}
		col := langColors[i%len(langColors)]
		growCls := "grow"
		if i > 0 {
			growCls = fmt.Sprintf("grow g%d", i+1)
		}
		fmt.Fprintf(&langBars, `<text x="548" y="%d" font-size="11.5" font-weight="600" fill="%s">%s</text>
    <rect x="656" y="%d" width="240" height="10" rx="5" fill="%s" stroke="%s" stroke-width="0.6"/>
    <rect class="%s" x="656" y="%d" width="%d" height="10" rx="5" fill="%s"/>
    <text x="946" y="%d" font-size="11.5" font-weight="700" fill="%s" text-anchor="end">%d%%</text>`+"\n    ",
			y, valCol, esc(l.Name),
			y-9, trackBg, border,
			growCls, y-9, w, col,
			y, labelCol, pct)
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 310" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="GitHub statistics and repository languages">
  <defs>
    <linearGradient id="gsAccent" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="50%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>
  <style>
    .mono { font-family: %s; }
    .sans { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif; }
    .grow { transform: scaleX(0); transform-origin: 656px 0; animation: grow .85s cubic-bezier(.2,.7,.2,1) forwards; }
    .g2{animation-delay:.08s}.g3{animation-delay:.16s}.g4{animation-delay:.24s}.g5{animation-delay:.32s}
    @keyframes grow { to { transform: scaleX(1); } }
    @media (prefers-reduced-motion:reduce) { .grow { animation: none; transform: scaleX(1); } }
  </style>

  <rect x="18" y="16" width="474" height="278" rx="14" fill="%s" stroke="%s" stroke-width="1.2"/>
  <rect x="508" y="16" width="474" height="278" rx="14" fill="%s" stroke="%s" stroke-width="1.2"/>
  <rect x="44" y="16" width="120" height="3.5" rx="1.75" fill="url(#gsAccent)"/>
  <rect x="534" y="16" width="120" height="3.5" rx="1.75" fill="url(#gsAccent)"/>

  <text class="sans" x="50" y="54" font-size="14" font-weight="700" letter-spacing="0.4" fill="%s">GITHUB OVERVIEW</text>
  <text class="mono" x="462" y="54" font-size="10.5" fill="%s" text-anchor="end">LIVE GRAPHQL</text>
  <line x1="50" y1="68" x2="462" y2="68" stroke="%s" stroke-width="1"/>

  <g class="sans">
    <rect x="50" y="88" width="196" height="84" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="66" y="114" font-size="10.5" font-weight="600" fill="%s" letter-spacing="0.7">YEAR CONTRIBUTIONS</text>
    <text x="66" y="152" font-size="30" font-weight="800" fill="%s">%s</text>

    <rect x="266" y="88" width="196" height="84" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="282" y="114" font-size="10.5" font-weight="600" fill="%s" letter-spacing="0.7">COMMIT CONTRIBUTIONS</text>
    <text x="282" y="152" font-size="30" font-weight="800" fill="%s">%s</text>

    <rect x="50" y="188" width="128" height="80" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="66" y="213" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">TOTAL REPOS</text>
    <text x="66" y="248" font-size="25" font-weight="800" fill="%s">%d</text>

    <rect x="192" y="188" width="128" height="80" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="208" y="213" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">AWS CERTS</text>
    <text x="208" y="248" font-size="25" font-weight="800" fill="%s">4x</text>

    <rect x="334" y="188" width="128" height="80" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="350" y="213" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">SHIPPED</text>
    <text x="350" y="248" font-size="25" font-weight="800" fill="%s">15+</text>
  </g>

  <text class="sans" x="548" y="54" font-size="14" font-weight="700" letter-spacing="0.4" fill="%s">TOP LANGUAGES</text>
  <text class="mono" x="946" y="54" font-size="10.5" fill="%s" text-anchor="end">BY REPO</text>
  <line x1="548" y1="68" x2="946" y2="68" stroke="%s" stroke-width="1"/>
  <g class="sans">
    %s
  </g>
</svg>`,
		green, blue, amber,
		monoFont,
		cardBg, border, cardBg, border,
		titleCol, labelCol, border,
		trackBg, border, labelCol, green, formatIntComma(stats.Contributions),
		trackBg, border, labelCol, blue, formatIntComma(stats.PublicCommits),
		trackBg, border, labelCol, valCol, stats.Repos,
		trackBg, border, labelCol, amber,
		trackBg, border, labelCol, valCol,
		titleCol, labelCol, border,
		strings.TrimSpace(langBars.String()))
}

func activitySvg(t Theme, stats Stats) string {
	pushes := stats.RecentPushes
	if len(pushes) == 0 {
		pushes = defaultStats.RecentPushes
	}
	if len(pushes) > 4 {
		pushes = pushes[:4]
	}

	var rows strings.Builder
	for i, p := range pushes {
		y := 102 + i*44
		fmt.Fprintf(&rows, `<g>
      <circle cx="58" cy="%d" r="3" fill="%s"/>
      <text class="mono" x="74" y="%d" font-size="13" font-weight="700" fill="%s">%s</text>
      <rect x="242" y="%d" width="92" height="18" rx="2" fill="%s" stroke="%s" stroke-width="0.8"/>
      <text class="mono" x="288" y="%d" font-size="9.5" fill="%s" text-anchor="middle">%s</text>
      <text class="mono" x="352" y="%d" font-size="11.5" fill="%s">%s</text>
      <text class="mono" x="948" y="%d" font-size="10.5" fill="%s" text-anchor="end">%s</text>
    </g>`+"\n    ",
			y-4, t.Accent, y, t.Ink, esc(truncate(p.Name, 18)),
			y-13, t.CoreBg, t.Rule,
			y-1, t.Accent, esc(strings.ToUpper(truncate(p.Lang, 11))),
			y, t.Bone, esc(truncate(p.Desc, 58)),
			y, t.Muted, esc(p.PushedAt))
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 280" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Recent repository pushes generated in Go">
  <style>
    .mono { font-family: %s; }
    .panel { fill: none; stroke: %s; stroke-width: 1; }
  </style>
  <rect class="panel" x="24" y="14" width="952" height="252" rx="2"/>
  <text class="mono" x="52" y="46" font-size="13" font-weight="700" letter-spacing="2.5" fill="%s">RECENT GITHUB ACTIVITY &#183; GO FEED</text>
  <text class="mono" x="948" y="46" font-size="10.5" letter-spacing="1.5" fill="%s" text-anchor="end">LIVE GRAPHQL SYNC</text>
  <line x1="52" y1="62" x2="948" y2="62" stroke="%s" stroke-width="1"/>
  %s
</svg>`, monoFont, t.Rule, t.Ink, t.Muted, t.Rule, strings.TrimSpace(rows.String()))
}

func heatmapSnakeSvg(t Theme, stats Stats) string {
	weeks := stats.RecentWeeks
	if len(weeks) < 12 {
		weeks = defaultStats.RecentWeeks
	}
	if len(weeks) > 52 {
		weeks = weeks[len(weeks)-52:]
	}

	const cell = 13
	const gap = 4
	const step = cell + gap
	startX := 60.0
	startY := 72.0

	maxDay := 1
	for _, w := range weeks {
		for _, cnt := range w.Days {
			if cnt > maxDay {
				maxDay = cnt
			}
		}
	}

	var cells strings.Builder
	var snakePath strings.Builder
	first := true

	for wIdx, w := range weeks {
		days := w.Days
		if len(days) == 0 {
			avg := w.Count / 7
			days = []int{avg, avg, avg, avg, avg, avg, w.Count - avg*6}
		}
		for dIdx := 0; dIdx < 7; dIdx++ {
			cnt := 0
			if dIdx < len(days) {
				cnt = days[dIdx]
			}
			fill := t.Heat0
			if cnt > 0 {
				ratio := float64(cnt) / float64(maxDay)
				switch {
				case ratio >= 0.75:
					fill = t.Heat4
				case ratio >= 0.50:
					fill = t.Heat3
				case ratio >= 0.25:
					fill = t.Heat2
				default:
					fill = t.Heat1
				}
			}
			x := int(startX) + wIdx*step
			y := int(startY) + dIdx*step
			fmt.Fprintf(&cells, `<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s"/>`+"\n    ", x, y, cell, cell, fill)
		}

		// Serpentine boustrophedon path across columns for animated monochrome snake
		colX := int(startX) + wIdx*step + cell/2
		if wIdx%2 == 0 {
			for dIdx := 0; dIdx < 7; dIdx++ {
				colY := int(startY) + dIdx*step + cell/2
				if first {
					fmt.Fprintf(&snakePath, "M%d %d", colX, colY)
					first = false
				} else {
					fmt.Fprintf(&snakePath, " L%d %d", colX, colY)
				}
			}
		} else {
			for dIdx := 6; dIdx >= 0; dIdx-- {
				colY := int(startY) + dIdx*step + cell/2
				fmt.Fprintf(&snakePath, " L%d %d", colX, colY)
			}
		}
	}

	dark := isDarkTheme(t)
	cardBg, border, titleCol, labelCol, snakeCol := "#0D1117", "#30363D", "#F0F6FC", "#8B949E", "#58A6FF"
	if !dark {
		cardBg, border, titleCol, labelCol, snakeCol = "#FFFFFF", "#D0D7DE", "#1F2328", "#656D76", "#0969DA"
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 246" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Live GitHub contribution matrix and animated Go snake">
  <defs>
    <linearGradient id="snAccent" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>
  <style>
    .mono { font-family: %s; }
    .sans { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif; }
    .snake { stroke: %s; stroke-width: 5; stroke-linecap: round; stroke-linejoin: round; stroke-dasharray: 120 6200; animation: slither 14s linear infinite; opacity: 0.95; }
    @keyframes slither { from { stroke-dashoffset: 6320; } to { stroke-dashoffset: 0; } }
    @media (prefers-reduced-motion: reduce) { .snake { animation: none; stroke-dasharray: none; opacity: 0.3; } }
  </style>
  <rect x="18" y="14" width="964" height="218" rx="14" fill="%s" stroke="%s" stroke-width="1.2"/>
  <rect x="44" y="14" width="160" height="3.5" rx="1.75" fill="url(#snAccent)"/>
  <text class="sans" x="52" y="45" font-size="14" font-weight="700" letter-spacing="0.4" fill="%s">CONTRIBUTION MATRIX &#183; LIVE SNAKE</text>
  <text class="mono" x="948" y="45" font-size="10.5" fill="%s" text-anchor="end">%s TOTAL &#183; %d WEEKS</text>
  <line x1="52" y1="57" x2="948" y2="57" stroke="%s" stroke-width="1"/>
  %s
  <path class="snake" d="%s"/>
  <g transform="translate(808, 203)">
    <text class="mono" x="0" y="9" font-size="9.5" fill="%s">Less</text>
    <rect x="30" y="0" width="10" height="10" rx="2" fill="%s"/>
    <rect x="44" y="0" width="10" height="10" rx="2" fill="%s"/>
    <rect x="58" y="0" width="10" height="10" rx="2" fill="%s"/>
    <rect x="72" y="0" width="10" height="10" rx="2" fill="%s"/>
    <rect x="86" y="0" width="10" height="10" rx="2" fill="%s"/>
    <text class="mono" x="103" y="9" font-size="9.5" fill="%s">More</text>
  </g>
</svg>`, t.Heat4, snakeCol, monoFont, snakeCol, cardBg, border, titleCol, labelCol, formatIntComma(stats.Contributions), len(weeks), border, strings.TrimSpace(cells.String()), snakePath.String(), labelCol, t.Heat0, t.Heat1, t.Heat2, t.Heat3, t.Heat4, labelCol)
}

type cadenceMetrics struct {
	CurrentStreak int
	CurrentRange  string
	LongestStreak int
	LongestRange  string
	BestDay       int
	BestDate      string
	AvgPerDay     float64
	Weekdays      [7]int // Sun..Sat
}

func computeStreakAndCadence(stats Stats) cadenceMetrics {
	days := stats.AllDays
	if len(days) == 0 {
		for _, w := range stats.RecentWeeks {
			for i, c := range w.Days {
				days = append(days, DayEntry{Date: fmt.Sprintf("%s+%d", w.Date, i), Count: c})
			}
		}
	}
	if len(days) == 0 {
		return cadenceMetrics{CurrentStreak: 3, CurrentRange: "active", LongestStreak: 14, LongestRange: "2026", BestDay: 28, BestDate: "2026-11-29", AvgPerDay: 1.5}
	}

	var m cadenceMetrics
	total := 0
	run := 0
	runStart := ""
	for i, d := range days {
		total += d.Count
		if d.Count > m.BestDay {
			m.BestDay = d.Count
			m.BestDate = d.Date
		}
		if tParsed, err := time.Parse("2006-01-02", d.Date); err == nil {
			m.Weekdays[int(tParsed.Weekday())] += d.Count
		} else {
			m.Weekdays[i%7] += d.Count
		}
		if d.Count > 0 {
			if run == 0 {
				runStart = d.Date
			}
			run++
			if run > m.LongestStreak {
				m.LongestStreak = run
				m.LongestRange = fmt.Sprintf("%s — %s", runStart, d.Date)
			}
		} else {
			run = 0
		}
	}

	// Current streak: allow today (last index) to be 0 if yesterday was active
	end := len(days) - 1
	if end >= 0 && days[end].Count == 0 && end-1 >= 0 && days[end-1].Count > 0 {
		end--
	}
	curStart := ""
	curEnd := ""
	for i := end; i >= 0 && days[i].Count > 0; i-- {
		m.CurrentStreak++
		curStart = days[i].Date
		if curEnd == "" {
			curEnd = days[i].Date
		}
	}
	if curStart != "" {
		m.CurrentRange = fmt.Sprintf("%s — %s", curStart, curEnd)
	} else {
		m.CurrentRange = "no active streak"
	}
	if m.LongestRange == "" {
		m.LongestRange = "—"
	}
	if m.BestDate == "" {
		m.BestDate = "—"
	}
	m.AvgPerDay = float64(total) / float64(len(days))
	return m
}

func streakCadenceSvg(t Theme, stats Stats) string {
	m := computeStreakAndCadence(stats)
	dark := isDarkTheme(t)
	cardBg, trackBg, border, titleCol, labelCol, valCol := "#0D1117", "#161B22", "#30363D", "#F0F6FC", "#8B949E", "#E6EDF3"
	green, blue, amber := "#39D353", "#58A6FF", "#F59E0B"
	if !dark {
		cardBg, trackBg, border, titleCol, labelCol, valCol = "#FFFFFF", "#F6F8FA", "#D0D7DE", "#1F2328", "#656D76", "#1F2328"
		green, blue, amber = "#1A7F37", "#0969DA", "#B45309"
	}

	order := []int{1, 2, 3, 4, 5, 6, 0} // Mon..Sun
	labels := []string{"MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"}
	maxWd := 1
	for _, v := range m.Weekdays {
		if v > maxWd {
			maxWd = v
		}
	}

	var wdBars strings.Builder
	for i, idx := range order {
		val := m.Weekdays[idx]
		y := 102 + i*24
		w := int(math.Round(float64(val) / float64(maxWd) * 280.0))
		if w < 10 && val > 0 {
			w = 10
		}
		fill := blue
		if val == maxWd {
			fill = green
		}
		fmt.Fprintf(&wdBars, `<text class="mono" x="548" y="%d" font-size="10.5" font-weight="600" fill="%s">%s</text>
    <rect x="594" y="%d" width="280" height="10" rx="5" fill="%s" stroke="%s" stroke-width="0.6"/>
    <rect x="594" y="%d" width="%d" height="10" rx="5" fill="%s"/>
    <text class="mono" x="946" y="%d" font-size="10.5" font-weight="700" fill="%s" text-anchor="end">%d</text>`+"\n    ",
			y, labelCol, labels[i],
			y-9, trackBg, border,
			y-9, w, fill,
			y, valCol, val)
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 280" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Go-computed streak telemetry and weekday coding cadence">
  <defs>
    <linearGradient id="stAccent" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="50%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>
  <style>
    .mono { font-family: %s; }
    .sans { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif; }
  </style>

  <rect x="18" y="16" width="474" height="248" rx="14" fill="%s" stroke="%s" stroke-width="1.2"/>
  <rect x="508" y="16" width="474" height="248" rx="14" fill="%s" stroke="%s" stroke-width="1.2"/>
  <rect x="44" y="16" width="120" height="3.5" rx="1.75" fill="url(#stAccent)"/>
  <rect x="534" y="16" width="120" height="3.5" rx="1.75" fill="url(#stAccent)"/>

  <text class="sans" x="50" y="50" font-size="14" font-weight="700" letter-spacing="0.4" fill="%s">STREAK ENGINE</text>
  <text class="mono" x="462" y="50" font-size="10.5" fill="%s" text-anchor="end">PURE GO</text>
  <line x1="50" y1="64" x2="462" y2="64" stroke="%s" stroke-width="1"/>

  <g class="sans">
    <rect x="50" y="82" width="196" height="90" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="66" y="106" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">CURRENT STREAK</text>
    <text x="66" y="140" font-size="26" font-weight="800" fill="%s">%d %s</text>
    <text class="mono" x="66" y="160" font-size="9.5" fill="%s">%s</text>

    <rect x="266" y="82" width="196" height="90" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="282" y="106" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">LONGEST STREAK</text>
    <text x="282" y="140" font-size="26" font-weight="800" fill="%s">%d %s</text>
    <text class="mono" x="282" y="160" font-size="9.5" fill="%s">%s</text>

    <rect x="50" y="186" width="236" height="58" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="66" y="208" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">PEAK SINGLE DAY</text>
    <text x="66" y="232" font-size="16" font-weight="700" fill="%s">%d <tspan font-size="11" font-weight="500" fill="%s">(%s)</tspan></text>

    <rect x="300" y="186" width="162" height="58" rx="10" fill="%s" stroke="%s" stroke-width="0.9"/>
    <text x="316" y="208" font-size="10" font-weight="600" fill="%s" letter-spacing="0.7">DAILY AVERAGE</text>
    <text x="316" y="232" font-size="16" font-weight="700" fill="%s">%.2f / DAY</text>
  </g>

  <text class="sans" x="548" y="50" font-size="14" font-weight="700" letter-spacing="0.4" fill="%s">WEEKDAY CADENCE</text>
  <text class="mono" x="946" y="50" font-size="10.5" fill="%s" text-anchor="end">LAST 365D</text>
  <line x1="548" y1="64" x2="946" y2="64" stroke="%s" stroke-width="1"/>
  %s
</svg>`,
		amber, green, blue,
		monoFont,
		cardBg, border, cardBg, border,
		titleCol, labelCol, border,
		trackBg, border, labelCol, blue, m.CurrentStreak, dayWord(m.CurrentStreak), labelCol, esc(m.CurrentRange),
		trackBg, border, labelCol, green, m.LongestStreak, dayWord(m.LongestStreak), labelCol, esc(m.LongestRange),
		trackBg, border, labelCol, amber, m.BestDay, labelCol, esc(m.BestDate),
		trackBg, border, labelCol, valCol, m.AvgPerDay,
		titleCol, labelCol, border,
		strings.TrimSpace(wdBars.String()))
}

func radarImpactSvg(t Theme, stats Stats) string {
	langs := stats.Languages
	if len(langs) < 3 {
		langs = defaultStats.Languages
	}
	if len(langs) > 5 {
		langs = langs[:5]
	}
	maxPct := 1
	for _, l := range langs {
		if l.Pct > maxPct {
			maxPct = l.Pct
		}
	}

	const cx, cy = 250.0, 166.0
	const maxR = 76.0
	angle0 := -math.Pi / 2.0

	var rings strings.Builder
	for _, scale := range []float64{0.33, 0.66, 1.0} {
		var pts []string
		for i := range langs {
			a := angle0 + float64(i)*2.0*math.Pi/float64(len(langs))
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", cx+math.Cos(a)*maxR*scale, cy+math.Sin(a)*maxR*scale))
		}
		fmt.Fprintf(&rings, `<polygon points="%s" fill="none" stroke="%s" stroke-width="0.9"/>`+"\n  ", strings.Join(pts, " "), t.Rule)
	}

	var axes strings.Builder
	var dataPts []string
	for i, l := range langs {
		a := angle0 + float64(i)*2.0*math.Pi/float64(len(langs))
		x2 := cx + math.Cos(a)*maxR
		y2 := cy + math.Sin(a)*maxR
		lx := cx + math.Cos(a)*(maxR+18)
		ly := cy + math.Sin(a)*(maxR+16) + 3
		anchor := "middle"
		if math.Cos(a) > 0.2 {
			anchor = "start"
		} else if math.Cos(a) < -0.2 {
			anchor = "end"
		}
		fmt.Fprintf(&axes, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="0.9"/>
  <text class="mono" x="%.1f" y="%.1f" font-size="9.5" fill="%s" text-anchor="%s">%s %d%%</text>`+"\n  ",
			cx, cy, x2, y2, t.Rule, lx, ly, t.Bone, anchor, esc(strings.ToUpper(l.Name)), l.Pct)

		r := math.Max(18.0, float64(l.Pct)/float64(maxPct)*maxR)
		dataPts = append(dataPts, fmt.Sprintf("%.1f,%.1f", cx+math.Cos(a)*r, cy+math.Sin(a)*r))
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 288" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Language radar polygon and GitHub engineering impact matrix">
  <style>
    .mono { font-family: %s; }
    .panel { fill: none; stroke: %s; stroke-width: 1; }
  </style>

  <rect class="panel" x="24" y="16" width="456" height="256" rx="2"/>
  <rect class="panel" x="520" y="16" width="456" height="256" rx="2"/>

  <text class="mono" x="52" y="48" font-size="13" font-weight="700" letter-spacing="2" fill="%s">LANGUAGE RADAR</text>
  <line x1="52" y1="62" x2="452" y2="62" stroke="%s" stroke-width="1"/>
  %s
  %s
  <polygon points="%s" fill="%s" fill-opacity="0.16" stroke="%s" stroke-width="1.8"/>

  <text class="mono" x="548" y="48" font-size="13" font-weight="700" letter-spacing="2" fill="%s">ENGINEERING IMPACT</text>
  <line x1="548" y1="62" x2="948" y2="62" stroke="%s" stroke-width="1"/>

  <text class="mono" x="548" y="102" font-size="11" fill="%s" letter-spacing="1">STARS EARNED</text><text class="mono" x="948" y="102" font-size="13" font-weight="700" fill="%s" text-anchor="end">%d</text>
  <text class="mono" x="548" y="138" font-size="11" fill="%s" letter-spacing="1">PULL REQUESTS</text><text class="mono" x="948" y="138" font-size="13" font-weight="700" fill="%s" text-anchor="end">%d</text>
  <text class="mono" x="548" y="174" font-size="11" fill="%s" letter-spacing="1">CODE REVIEWS</text><text class="mono" x="948" y="174" font-size="13" font-weight="700" fill="%s" text-anchor="end">%d</text>
  <text class="mono" x="548" y="210" font-size="11" fill="%s" letter-spacing="1">ISSUES OPENED</text><text class="mono" x="948" y="210" font-size="13" font-weight="700" fill="%s" text-anchor="end">%d</text>
  <text class="mono" x="548" y="246" font-size="11" fill="%s" letter-spacing="1">PUBLIC COMMITS</text><text class="mono" x="948" y="246" font-size="13" font-weight="700" fill="%s" text-anchor="end">%d</text>
</svg>`,
		monoFont, t.Rule,
		t.Ink, t.Rule,
		strings.TrimSpace(rings.String()),
		strings.TrimSpace(axes.String()),
		strings.Join(dataPts, " "), t.Ink, t.Ink,
		t.Ink, t.Rule,
		t.Bone, t.Ink, stats.TotalStars,
		t.Bone, t.Ink, stats.TotalPRs,
		t.Bone, t.Ink, stats.TotalReviews,
		t.Bone, t.Ink, stats.TotalIssues,
		t.Bone, t.Accent, stats.PublicCommits)
}

func quoteSvg(t Theme) string {
	quotes := []struct {
		text, author string
	}{
		{"Clear is better than clever.", "Rob Pike · Go Proverb"},
		{"Simplicity is prerequisite for reliability.", "Edsger W. Dijkstra"},
		{"Don't communicate by sharing memory; share memory by communicating.", "Rob Pike · Go Proverb"},
		{"Make the change easy, then make the easy change.", "Kent Beck"},
		{"A little copying is better than a little dependency.", "Rob Pike · Go Proverb"},
	}
	idx := time.Now().UTC().YearDay() % len(quotes)
	q := quotes[idx]

	return fmt.Sprintf(`<svg viewBox="0 0 1000 96" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Engineering quote">
  <style>
    .mono { font-family: %s; }
  </style>
  <rect x="24" y="10" width="952" height="76" rx="2" fill="%s" stroke="%s" stroke-width="1"/>
  <text class="mono" x="52" y="44" font-size="13.5" fill="%s">&#8220;%s&#8221;</text>
  <text class="mono" x="948" y="68" font-size="10.5" fill="%s" letter-spacing="1.5" text-anchor="end">&#8212; %s</text>
</svg>`, monoFont, t.CoreBg, t.Rule, t.Bone, esc(q.text), t.Muted, esc(q.author))
}

func timelineSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1200 250" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Timeline: KIET CSE foundation, full-stack platforms, medical AI systems, 4x AWS certifications, now shipping">
  <style>
    .mono { font-family: %s; }
    .axis { stroke: %s; stroke-width: 1; stroke-dasharray: 1110; stroke-dashoffset: 1110; animation: draw 2.4s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .m { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from{opacity:0;transform:translateY(8px)} to{opacity:1;transform:translateY(0)} }
    .m1{animation-delay:.4s}.m2{animation-delay:.9s}.m3{animation-delay:1.4s}.m4{animation-delay:1.7s}.m5{animation-delay:2.0s}.m6{animation-delay:2.3s}.m7{animation-delay:2.6s}
    .pulse { animation: pulse 2.6s ease-in-out infinite; }
    @keyframes pulse { 0%%,100%%{opacity:1} 50%%{opacity:.35} }
    .ring { animation: ring 2.6s ease-out infinite; transform-origin: 1030px 125px; }
    @keyframes ring { 0%%{transform:scale(.4);opacity:.8} 80%%,100%%{transform:scale(3);opacity:0} }
    @media (prefers-reduced-motion: reduce) {
      .axis,.m,.pulse,.ring { animation: none; } .axis{stroke-dashoffset:0} .m{opacity:1} .ring{opacity:0}
    }
  </style>

  <line class="axis" x1="48" y1="125" x2="1152" y2="125"/>

  <g class="m m1">
    <circle cx="88" cy="125" r="4" fill="%s"/>
    <line x1="88" y1="121" x2="88" y2="96" stroke="%s"/>
    <text fill="%s" class="mono" x="88" y="74" font-size="11" letter-spacing="2" text-anchor="middle">B.TECH</text>
    <text fill="%s" class="mono" x="88" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">KIET CSE &#183; core CS</text>
  </g>

  <g class="m m2">
    <circle cx="290" cy="125" r="4" fill="%s"/>
    <line x1="290" y1="129" x2="290" y2="154" stroke="%s"/>
    <text fill="%s" class="mono" x="290" y="172" font-size="11" letter-spacing="2" text-anchor="middle">2024</text>
    <text fill="%s" class="mono" x="290" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">Full-Stack Web &#183; U-Cab</text>
  </g>

  <g class="m m3">
    <circle cx="515" cy="125" r="4" fill="%s"/>
    <line x1="515" y1="121" x2="515" y2="96" stroke="%s"/>
    <text fill="%s" class="mono" x="515" y="74" font-size="11" letter-spacing="2" text-anchor="middle">2025</text>
    <text fill="%s" class="mono" x="515" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">DentSAM &#183; MediBook &#183; Converso</text>
  </g>

  <g class="m m4">
    <circle cx="725" cy="125" r="4" fill="%s"/>
    <line x1="725" y1="129" x2="725" y2="154" stroke="%s"/>
    <text fill="%s" class="mono" x="725" y="172" font-size="11" letter-spacing="2" text-anchor="middle">2025 &#8211; 26</text>
    <text fill="%s" class="mono" x="725" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">NASSCOM + Cloud Practitioner</text>
  </g>

  <g class="m m5">
    <circle cx="885" cy="125" r="4" fill="%s"/>
    <line x1="885" y1="121" x2="885" y2="96" stroke="%s"/>
    <text fill="%s" class="mono" x="885" y="74" font-size="11" letter-spacing="2" text-anchor="middle">2026</text>
    <text fill="%s" class="mono" x="885" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">AWS ML Eng &amp; CloudOps Assoc.</text>
  </g>

  <g class="m m6">
    <circle class="ring" cx="1030" cy="125" r="4" stroke="%s" fill="none"/>
    <circle class="pulse" cx="1030" cy="125" r="4.5" fill="%s"/>
    <line x1="1030" y1="129" x2="1030" y2="154" stroke="%s"/>
    <text fill="%s" class="mono" x="1030" y="172" font-size="11" letter-spacing="2" text-anchor="middle">NOW</text>
    <text fill="%s" class="mono" x="1030" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">Go · SDE &amp; AI/ML</text>
  </g>

  <g class="m m7">
    <circle cx="1152" cy="125" r="3" fill="%s"/>
    <text fill="%s" class="mono" x="1152" y="105" font-size="10" letter-spacing="2" text-anchor="end">NEXT &#8594;</text>
    <text fill="%s" class="mono" x="1152" y="150" font-size="13" text-anchor="end">building at scale</text>
  </g>
</svg>`,
		monoFont, t.Rule,
		t.Bone, t.Rule, t.Accent, t.Bone,
		t.Bone, t.Rule, t.Accent, t.Bone,
		t.Bone, t.Rule, t.Accent, t.Bone,
		t.Bone, t.Rule, t.Accent, t.Bone,
		t.Bone, t.Rule, t.Accent, t.Bone,
		t.Accent, t.Accent, t.Rule, t.Accent, t.Bone,
		t.Dim, t.Dim, t.Dim)
}

func experienceSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 370" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Credentials and Engineering Journey">
  <style>
    .mono { font-family: %s; }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(8px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.15s} .a2{animation-delay:.35s} .a3{animation-delay:.55s} .a4{animation-delay:.75s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <line x1="120" y1="10" x2="120" y2="360" stroke="%s" stroke-width="1" opacity=".4"/>

  <g class="rise a1">
    <text class="mono" x="48" y="42"  font-size="12" fill="%s" letter-spacing="2">2026</text>
    <text class="mono" x="136" y="42"  font-size="15" fill="%s">Amazon Web Services &#183; Machine Learning Engineer &amp; CloudOps Associate</text>
    <text class="mono" x="136" y="68"  font-size="14" fill="%s">validated SageMaker, Bedrock &amp; MLOps pipelines alongside CloudWatch observability &amp; IAM security</text>
    <text class="mono" x="136" y="90"  font-size="14" fill="%s">4x AWS Certified (MLA &#183; CloudOps &#183; AI Practitioner &#183; Cloud Practitioner)</text>
  </g>

  <g class="rise a2">
    <text class="mono" x="48" y="138" font-size="12" fill="%s" letter-spacing="2">2025&#8211;26</text>
    <text class="mono" x="136" y="138" font-size="15" fill="%s">Full Stack &amp; AI Systems Builder &#183; 15+ Production &amp; Open-Source Projects</text>
    <text class="mono" x="136" y="164" font-size="14" fill="%s">shipped DentSAM (YOLO11 FastAPI diagnostics) &#183; MediBook (Drizzle Postgres clinic SaaS)</text>
    <text class="mono" x="136" y="186" font-size="14" fill="%s">built Converso Voice AI &#183; MediCare React Native mobile &#183; Echo AI Gemini assistant</text>
  </g>

  <g class="rise a3">
    <text class="mono" x="48" y="234" font-size="12" fill="%s" letter-spacing="2">2025</text>
    <text class="mono" x="136" y="234" font-size="15" fill="%s">FutureSkills / NASSCOM &#183; Cloud Computing Engineering Certificate</text>
    <text class="mono" x="136" y="260" font-size="14" fill="%s">credential ID 161138285 &#8212; distributed compute architecture, Linux automation &amp; CI/CD workflows</text>
    <text class="mono" x="136" y="282" font-size="14" fill="%s">built live serverless Vercel endpoints &amp; Dockerized inference containers</text>
  </g>

  <g class="rise a4">
    <text class="mono" x="48" y="330" font-size="12" fill="%s" letter-spacing="2">B.TECH</text>
    <text class="mono" x="136" y="330" font-size="15" fill="%s">KIET Group of Institutions &#183; Computer Science &amp; Engineering</text>
    <text class="mono" x="136" y="356" font-size="14" fill="%s">algorithms &#183; operating systems &#183; distributed systems &#183; applied deep learning</text>
  </g>
</svg>`,
		monoFont, t.Rule,
		t.Accent, t.Bone, t.Muted, t.Muted,
		t.Accent, t.Bone, t.Muted, t.Muted,
		t.Accent, t.Bone, t.Muted, t.Muted,
		t.Accent, t.Bone, t.Muted)
}

func stackSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 245" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Technical stack: Languages, Frontend, Mobile, Backend, Data, AI/ML, Cloud">
  <style>
    .mono { font-family: %s; }
    .rise { opacity: 0; animation: rise .65s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(6px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.1s}.a2{animation-delay:.2s}.a3{animation-delay:.3s}.a4{animation-delay:.4s}.a5{animation-delay:.5s}.a6{animation-delay:.6s}.a7{animation-delay:.7s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <line x1="138" y1="8" x2="138" y2="230" stroke="%s" stroke-width="1" opacity=".4"/>

  <text class="mono rise a1" x="48"  y="32"  font-size="12" fill="%s" letter-spacing="2">LANGUAGES</text>
  <text class="mono rise a1" x="154" y="32"  font-size="15" fill="%s">Go &#183; TypeScript &#183; JavaScript &#183; Python &#183; Java &#183; SQL &#183; C++</text>

  <text class="mono rise a2" x="48"  y="64"  font-size="12" fill="%s" letter-spacing="2">FRONTEND</text>
  <text class="mono rise a2" x="154" y="64"  font-size="15" fill="%s">React &#183; Next.js &#183; Three.js &#183; Vue.js &#183; Tailwind CSS &#183; Shadcn UI</text>

  <text class="mono rise a3" x="48"  y="96"  font-size="12" fill="%s" letter-spacing="2">MOBILE</text>
  <text class="mono rise a3" x="154" y="96"  font-size="15" fill="%s">React Native (Expo) &#183; NativeWind &#183; Appwrite</text>

  <text class="mono rise a4" x="48"  y="128" font-size="12" fill="%s" letter-spacing="2">BACKEND</text>
  <text class="mono rise a4" x="154" y="128" font-size="15" fill="%s">Go (Gin / Fiber) &#183; Node.js &#183; Express &#183; FastAPI &#183; Spring Boot</text>

  <text class="mono rise a5" x="48"  y="160" font-size="12" fill="%s" letter-spacing="2">DATA</text>
  <text class="mono rise a5" x="154" y="160" font-size="15" fill="%s">PostgreSQL &#183; Drizzle ORM &#183; Prisma &#183; Supabase &#183; MongoDB &#183; Neon</text>

  <text class="mono rise a6" x="48"  y="192" font-size="12" fill="%s" letter-spacing="2">AI / ML</text>
  <text class="mono rise a6" x="154" y="192" font-size="15" fill="%s">PyTorch &#183; YOLO11 &#183; AWS SageMaker &#183; Bedrock &#183; Gemini &#183; Vapi Voice</text>

  <text class="mono rise a7" x="48"  y="224" font-size="12" fill="%s" letter-spacing="2">CLOUD / OPS</text>
  <text class="mono rise a7" x="154" y="224" font-size="15" fill="%s">AWS &#183; Docker &#183; Kubernetes &#183; Linux &#183; GitHub Actions &#183; Vercel</text>
</svg>`,
		monoFont, t.Rule,
		t.Muted, t.Bone,
		t.Muted, t.Bone,
		t.Muted, t.Bone,
		t.Muted, t.Bone,
		t.Muted, t.Bone,
		t.Muted, t.Bone,
		t.Muted, t.Bone)
}

func footerSvg(t Theme) string {
	return fmt.Sprintf(`<svg viewBox="0 0 1000 110" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Status: building. India. udaysharma.me">
  <style>
    .mono { font-family: %s; }
    .draw { stroke: %s; stroke-width: 1; stroke-dasharray: 1000; stroke-dashoffset: 1000; animation: d 1.6s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes d { to { stroke-dashoffset: 0; } }
    .dot { animation: p 2.4s ease-in-out infinite; }
    .ring { animation: r 2.4s ease-out infinite; transform-origin: 60px 64px; }
    @keyframes p { 0%%,100%%{opacity:1} 50%%{opacity:.35} }
    @keyframes r { 0%%{transform:scale(.4);opacity:.8} 80%%,100%%{transform:scale(2.6);opacity:0} }
    @media (prefers-reduced-motion: reduce) { .draw,.dot,.ring{animation:none} .draw{stroke-dashoffset:0} .ring{opacity:0} }
  </style>
  <line class="draw" x1="48" y1="24" x2="952" y2="24"/>
  <circle class="ring" cx="60" cy="64" r="5" stroke="%s" stroke-width="1" fill="none"/>
  <circle class="dot" cx="60" cy="64" r="4" fill="%s"/>
  <text class="mono" x="82" y="62" font-size="12" letter-spacing="3" fill="%s">STATUS &#8212; BUILDING</text>
  <text class="mono" x="82" y="82" font-size="11" letter-spacing="2" fill="%s">shipping Go services, full-stack platforms, medical AI &amp; cloud</text>
  <text class="mono" x="952" y="66" font-size="15" text-anchor="end" fill="%s">udaysharma.me&#160;&#160;&#183;&#160;&#160;India&#160;&#160;&#183;&#160;&#160;&#169; 2026</text>
</svg>`, monoFont, t.Rule, t.Accent, t.Accent, t.Bone, t.Muted, t.Muted)
}

func badgeSvg(label string, iconFn func(string) string, t Theme) string {
	textW := int(math.Round(float64(len(label)) * 8.0))
	padL := 12
	iconW := 14
	gap := 8
	padR := 14
	width := padL + iconW + gap + textW + padR
	textX := padL + iconW + gap
	return fmt.Sprintf(`<svg width="%d" height="28" viewBox="0 0 %d 28" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="%s">
  <rect x="0.5" y="0.5" width="%d" height="27" rx="2" fill="%s" stroke="%s" stroke-width="1"/>
  <g transform="translate(%d, 7)">
    %s
  </g>
  <text x="%d" y="18" font-family='%s' font-size="11" font-weight="700" letter-spacing="1.2" fill="%s">%s</text>
</svg>`, width, width, esc(label), width-1, t.NodeBg, t.Rule, padL, iconFn(t.Ink), textX, monoFont, t.Ink, esc(label))
}

var badgeIcons = map[string]func(string) string{
	"portfolio": func(c string) string {
		return fmt.Sprintf(`<circle cx="7" cy="7" r="5.5" stroke="%s" stroke-width="1.25"/><ellipse cx="7" cy="7" rx="2.6" ry="5.5" stroke="%s" stroke-width="1.15"/><line x1="1.8" y1="7" x2="12.2" y2="7" stroke="%s" stroke-width="1.15"/>`, c, c, c)
	},
	"resume": func(c string) string {
		return fmt.Sprintf(`<path d="M3 1.5H8.5L11.5 4.5V12.5H3V1.5Z" stroke="%s" stroke-width="1.25" stroke-linejoin="round"/><path d="M8.5 1.5V4.5H11.5" stroke="%s" stroke-width="1.2" stroke-linejoin="round"/><line x1="5" y1="7.5" x2="9.5" y2="7.5" stroke="%s" stroke-width="1.15"/><line x1="5" y1="10" x2="9.5" y2="10" stroke="%s" stroke-width="1.15"/>`, c, c, c, c)
	},
	"linkedin": func(c string) string {
		return fmt.Sprintf(`<rect x="1.5" y="1.5" width="11" height="11" rx="1.8" stroke="%s" stroke-width="1.25"/><circle cx="4.3" cy="4.7" r="0.9" fill="%s"/><line x1="4.3" y1="6.6" x2="4.3" y2="10.2" stroke="%s" stroke-width="1.4"/><path d="M6.8 10.2V6.6M6.8 8.0C6.8 6.9 9.7 6.8 9.7 8.1V10.2" stroke="%s" stroke-width="1.35" stroke-linecap="round"/>`, c, c, c, c)
	},
	"leetcode": func(c string) string {
		return fmt.Sprintf(`<path d="M8.4 2.2L3.5 7.1L8.4 11.8" stroke="%s" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/><path d="M6.8 4.4L9.2 6.8C9.8 7.4 9.8 8.4 9.2 9.0L6.8 11.4" stroke="%s" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/><line x1="6.4" y1="7.1" x2="11.8" y2="7.1" stroke="%s" stroke-width="1.35" stroke-linecap="round"/>`, c, c, c)
	},
	"email": func(c string) string {
		return fmt.Sprintf(`<rect x="1.5" y="2.8" width="11" height="8.4" rx="1.2" stroke="%s" stroke-width="1.25"/><path d="M2.2 3.5L7 7.6L11.8 3.5" stroke="%s" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"/>`, c, c)
	},
}

func contributionGraphSvg(t Theme, stats Stats) string {
	weeks := stats.RecentWeeks
	if len(weeks) <= 1 {
		weeks = defaultStats.RecentWeeks
	}
	maxCount := 10
	for _, w := range weeks {
		if w.Count > maxCount {
			maxCount = w.Count
		}
	}
	niceMax := int(math.Ceil(float64(maxCount)/10.0) * 10)
	const x0, x1 = 64.0, 944.0
	const yTop, yBot = 86.0, 248.0
	chartW := x1 - x0
	chartH := yBot - yTop

	type coord struct {
		Date  string
		Count int
		X, Y  float64
	}
	coords := make([]coord, len(weeks))
	denom := float64(len(weeks) - 1)
	if denom < 1 {
		denom = 1
	}
	for i, w := range weeks {
		x := x0 + (float64(i)/denom)*chartW
		y := yBot - (float64(w.Count)/float64(niceMax))*chartH
		coords[i] = coord{
			Date:  w.Date,
			Count: w.Count,
			X:     math.Round(x*10) / 10,
			Y:     math.Round(y*10) / 10,
		}
	}

	ptStrs := make([]string, len(coords))
	for i, c := range coords {
		ptStrs[i] = fmt.Sprintf("%.1f,%.1f", c.X, c.Y)
	}
	linePts := strings.Join(ptStrs, " ")
	areaPts := fmt.Sprintf("%.0f,%.0f %s %.0f,%.0f", x0, yBot, linePts, x1, yBot)
	midTick := niceMax / 2

	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	seenMonths := make(map[string]bool)
	var xLabels strings.Builder
	for _, c := range coords {
		if len(c.Date) < 7 {
			continue
		}
		ym := c.Date[:7]
		if seenMonths[ym] {
			continue
		}
		seenMonths[ym] = true
		if c.X < x0+18 || c.X > x1-12 {
			continue
		}
		mLabel := c.Date[5:7]
		var mIdx int
		if _, err := fmt.Sscanf(mLabel, "%d", &mIdx); err == nil && mIdx >= 1 && mIdx <= 12 {
			mLabel = months[mIdx-1]
		}
		fmt.Fprintf(&xLabels, `<text class="mono" x="%.1f" y="272" font-size="9.5" fill="%s" text-anchor="middle">%s</text>`+"\n    ", c.X, t.Muted, esc(mLabel))
	}

	var dots strings.Builder
	for i, c := range coords {
		r := "1.6"
		fill := t.Rule
		if c.Count > 0 {
			r = "2.6"
			fill = t.Ink
		}
		fmt.Fprintf(&dots, `<circle class="pt" style="animation-delay:%.2fs" cx="%.1f" cy="%.1f" r="%s" fill="%s"/>`+"\n    ", 0.35+float64(i)*0.02, c.X, c.Y, r, fill)
	}

	return fmt.Sprintf(`<svg viewBox="0 0 1000 306" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Contribution telemetry across the past 53 weeks">
  <style>
    .mono { font-family: %s; }
    .panel { fill: none; stroke: %s; stroke-width: 1; }
    .grid { stroke: %s; stroke-width: 0.8; stroke-dasharray: 3 4; opacity: 0.55; }
    .line { stroke: %s; stroke-width: 1.8; fill: none; stroke-dasharray: 2200; stroke-dashoffset: 2200; animation: draw 1.8s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .area { opacity: 0; animation: fade .9s ease .5s forwards; }
    .pt { opacity: 0; animation: fade .35s ease forwards; }
    @keyframes fade { to { opacity: 1; } }
    @media (prefers-reduced-motion: reduce) { .line,.area,.pt { animation: none; } .line { stroke-dashoffset: 0; } .area,.pt { opacity: 1; } }
  </style>
  <defs>
    <linearGradient id="contribGrad" x1="0" y1="%.0f" x2="0" y2="%.0f" gradientUnits="userSpaceOnUse">
      <stop offset="0%%" stop-color="%s" stop-opacity="0.22"/>
      <stop offset="100%%" stop-color="%s" stop-opacity="0"/>
    </linearGradient>
  </defs>

  <rect class="panel" x="24" y="16" width="952" height="274" rx="2"/>
  <text class="mono" x="52" y="48" font-size="13" font-weight="700" letter-spacing="2.5" fill="%s">CONTRIBUTION TELEMETRY &#183; %d WEEKS</text>
  <text class="mono" x="948" y="48" font-size="11" letter-spacing="1.5" text-anchor="end" fill="%s">%d YEAR CONTRIBUTIONS &#183; PEAK %d/WK</text>
  <line x1="52" y1="62" x2="948" y2="62" stroke="%s" stroke-width="1"/>

  <line class="grid" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>
  <line class="grid" x1="%.0f" y1="%d" x2="%.0f" y2="%d"/>
  <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="%s" stroke-width="1"/>

  <text class="mono" x="54" y="%.0f" font-size="9.5" text-anchor="end" fill="%s">%d</text>
  <text class="mono" x="54" y="%d" font-size="9.5" text-anchor="end" fill="%s">%d</text>
  <text class="mono" x="54" y="%.0f" font-size="9.5" text-anchor="end" fill="%s">0</text>

  <polygon class="area" points="%s" fill="url(#contribGrad)"/>
  <polyline class="line" points="%s"/>
  %s
  %s
</svg>`,
		monoFont, t.Rule, t.Rule, t.Ink,
		yTop, yBot, t.Ink, t.Ink,
		t.Ink, len(weeks), t.Muted, stats.Contributions, maxCount, t.Rule,
		x0, yTop, x1, yTop,
		x0, int(math.Round((yTop+yBot)/2)), x1, int(math.Round((yTop+yBot)/2)),
		x0, yBot, x1, yBot, t.Rule,
		yTop+3, t.Dim, niceMax,
		int(math.Round((yTop+yBot)/2))+3, t.Dim, midTick,
		yBot+3, t.Dim,
		areaPts, linePts,
		strings.TrimSpace(dots.String()),
		strings.TrimSpace(xLabels.String()))
}

func generateAll(baseDir string, stats Stats) error {
	for _, mode := range []string{"dark", "light"} {
		theme := themes[mode]
		dir := filepath.Join(baseDir, mode)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}

		files := map[string]string{
			"badge-portfolio.svg":    badgeSvg("PORTFOLIO", badgeIcons["portfolio"], theme),
			"badge-resume.svg":       badgeSvg("RESUME", badgeIcons["resume"], theme),
			"badge-linkedin.svg":     badgeSvg("LINKEDIN", badgeIcons["linkedin"], theme),
			"badge-leetcode.svg":     badgeSvg("LEETCODE", badgeIcons["leetcode"], theme),
			"badge-email.svg":        badgeSvg("EMAIL", badgeIcons["email"], theme),
			"header-v1.svg":          headerSvg(theme),
			"s01.svg":                sectionDivider("01", "WHOAMI", "~/01-whoami", theme),
			"whoami.svg":             whoamiSvg(theme),
			"s02.svg":                sectionDivider("02", "SYSTEM MAP", "~/02-system-map", theme),
			"ecosystem.svg":          ecosystemSvg(theme),
			"s03.svg":                sectionDivider("03", "PROJECTS", "~/03-projects", theme),
			"projects.svg":           projectsSvg(theme),
			"s04.svg":                sectionDivider("04", "TELEMETRY", "~/04-telemetry", theme),
			"telemetry.svg":          telemetrySvg(theme, stats),
			"github-stats.svg":       githubStatsSvg(theme, stats),
			"contribution-graph.svg": contributionGraphSvg(theme, stats),
			"activity.svg":           activitySvg(theme, stats),
			"snake.svg":              heatmapSnakeSvg(theme, stats),
			"streak-cadence.svg":     streakCadenceSvg(theme, stats),
			"radar-impact.svg":       radarImpactSvg(theme, stats),
			"quote.svg":              quoteSvg(theme),
			"s05.svg":                sectionDivider("05", "THE ROUTE", "~/05-the-route", theme),
			"timeline.svg":           timelineSvg(theme),
			"experience.svg":         experienceSvg(theme),
			"s06.svg":                sectionDivider("06", "STACK", "~/06-stack", theme),
			"stack.svg":              stackSvg(theme),
			"footer.svg":             footerSvg(theme),
		}

		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	stats := fetchLiveStats()
	if err := generateAll("readme-assets", stats); err != nil {
		panic(err)
	}
	fmt.Printf("Generated monochrome dark/light SVGs with Go (54 files) — repos=%d, contributions=%d.\n", stats.Repos, stats.Contributions)
}
