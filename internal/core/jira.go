package core

// Jira Data Center read-only client skeleton (spec 18.8).
// Capability discovery first; never assume Cloud APIs or field IDs.
// Auth: personal access token from environment reference only
// (HERDINGCATS_JIRA_TOKEN), base URL from HERDINGCATS_JIRA_URL. Nothing stored.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type JiraClient struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func NewJiraFromEnv() (*JiraClient, error) {
	base := strings.TrimRight(os.Getenv("HERDINGCATS_JIRA_URL"), "/")
	if base == "" {
		return nil, fmt.Errorf("HERDINGCATS_JIRA_URL is not set (e.g. https://jira.example.corp); Jira integration is opt-in and read-only by default")
	}
	return &JiraClient{BaseURL: base, Token: os.Getenv("HERDINGCATS_JIRA_TOKEN"),
		HTTP: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (j *JiraClient) get(path string) (map[string]any, error) {
	req, err := http.NewRequest("GET", j.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if j.Token != "" {
		req.Header.Set("Authorization", "Bearer "+j.Token)
	}
	resp, err := j.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jira request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("jira %s -> HTTP %d: %s", path, resp.StatusCode, truncate(string(body), 200))
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("jira response is not JSON: %w", err)
	}
	return out, nil
}

// ServerInfo discovers deployment type/version (Data Center vs Cloud).
func (j *JiraClient) ServerInfo() (map[string]any, error) {
	return j.get("/rest/api/2/serverInfo")
}

type JiraIssue struct {
	Key      string `json:"key"`
	Summary  string `json:"summary"`
	Status   string `json:"status"`
	Assignee string `json:"assignee,omitempty"`
	Updated  string `json:"updated,omitempty"`
}

// Search runs JQL with pagination (startAt/maxResults), read-only.
func (j *JiraClient) Search(jql string, maxResults int) ([]JiraIssue, int, error) {
	if maxResults <= 0 {
		maxResults = 50
	}
	var issues []JiraIssue
	total := 0
	for startAt := 0; ; startAt += maxResults {
		q := url.Values{}
		q.Set("jql", jql)
		q.Set("startAt", fmt.Sprint(startAt))
		q.Set("maxResults", fmt.Sprint(maxResults))
		q.Set("fields", "summary,status,assignee,updated")
		page, err := j.get("/rest/api/2/search?" + q.Encode())
		if err != nil {
			return issues, total, err
		}
		if t, ok := page["total"].(float64); ok {
			total = int(t)
		}
		rawIssues, _ := page["issues"].([]any)
		for _, ri := range rawIssues {
			m, _ := ri.(map[string]any)
			fields, _ := m["fields"].(map[string]any)
			issue := JiraIssue{Key: fmt.Sprint(m["key"]), Summary: fmt.Sprint(fields["summary"])}
			if st, ok := fields["status"].(map[string]any); ok {
				issue.Status = fmt.Sprint(st["name"])
			}
			if up, ok := fields["updated"].(string); ok {
				issue.Updated = up
			}
			if as, ok := fields["assignee"].(map[string]any); ok {
				issue.Assignee = fmt.Sprint(as["displayName"])
			}
			issues = append(issues, issue)
		}
		if len(rawIssues) < maxResults || len(issues) >= total {
			break
		}
	}
	return issues, total, nil
}

func (a *app) cmdJira(args []string) error {
	if len(args) == 0 {
		return usageErr("jira doctor|search \"<JQL>\"")
	}
	client, err := NewJiraFromEnv()
	if err != nil {
		return err
	}
	switch args[0] {
	case "doctor":
		info, err := client.ServerInfo()
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(info)
			return nil
		}
		a.printf("Jira server: version=%v deploymentType=%v baseUrl=%v", info["version"], info["deploymentType"], info["baseUrl"])
		a.printf("Mode: read-only. Writes (create/update/transition) require preview + approval and are not enabled in v0.1.")
		return nil
	case "search":
		pos, _ := parseArgs(args[1:])
		if len(pos) < 1 {
			return usageErr("jira search \"<JQL>\"")
		}
		issues, total, err := client.Search(strings.Join(pos, " "), 50)
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(map[string]any{"total": total, "issues": issues})
			return nil
		}
		a.printf("(%d issues total, showing %d)", total, len(issues))
		for _, i := range issues {
			a.printf("%-14s [%-16s] %s (%s)", i.Key, i.Status, i.Summary, i.Assignee)
		}
		return nil
	}
	return usageErr("jira doctor|search \"<JQL>\"")
}
