package site

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RepoInfo is the subset of the GitHub repo API the site shows.
type RepoInfo struct {
	FullName string    `json:"full_name"`
	HTMLURL  string    `json:"html_url"`
	Language string    `json:"language"`
	Stars    int       `json:"stargazers_count"`
	PushedAt time.Time `json:"pushed_at"`
	Topics   []string  `json:"topics"`
	License  *struct {
		SPDX string `json:"spdx_id"`
	} `json:"license"`
}

// fetchRepos returns live stats for repos, falling back to the on-disk cache
// whenever the API is unreachable, rate-limited, or offline is set. A missing
// repo never fails the build: the card just renders without stats.
func fetchRepos(repos []string, cachePath string, offline bool) map[string]*RepoInfo {
	cache := map[string]*RepoInfo{}
	if b, err := os.ReadFile(cachePath); err == nil {
		if err := json.Unmarshal(b, &cache); err != nil {
			log.Printf("github: ignoring unreadable cache %s: %v", cachePath, err)
			cache = map[string]*RepoInfo{}
		}
	}
	if offline {
		return cache
	}

	client := &http.Client{Timeout: 10 * time.Second}
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GH_TOKEN")
	}
	changed := false
	for _, repo := range repos {
		info, err := fetchRepo(client, token, repo)
		if err != nil {
			log.Printf("github: %s: %v (using cache)", repo, err)
			continue
		}
		cache[repo] = info
		changed = true
	}
	if changed {
		if err := writeJSON(cachePath, cache); err != nil {
			log.Printf("github: cache not saved: %v", err)
		}
	}
	return cache
}

func fetchRepo(c *http.Client, token, repo string) (*RepoInfo, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/repos/"+repo, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	var info RepoInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	if info.FullName == "" {
		return nil, errors.New("empty response")
	}
	return &info, nil
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// WorkflowRun is the latest successful run of a GitHub Actions workflow.
type WorkflowRun struct {
	URL     string         `json:"url"`
	Created time.Time      `json:"created"`
	Seconds int            `json:"seconds"`
	Jobs    map[string]Job `json:"jobs"` // by job display name
}

type Job struct {
	Seconds    int    `json:"seconds"`
	Conclusion string `json:"conclusion"`
}

// fetchRuns returns the latest successful run for each "repo|workflow|branch"
// key, with the same cache-and-fallback rules as fetchRepos.
func fetchRuns(keys []string, cachePath string, offline bool) map[string]*WorkflowRun {
	cache := map[string]*WorkflowRun{}
	if b, err := os.ReadFile(cachePath); err == nil {
		if err := json.Unmarshal(b, &cache); err != nil {
			cache = map[string]*WorkflowRun{}
		}
	}
	if offline || len(keys) == 0 {
		return cache
	}
	client := &http.Client{Timeout: 10 * time.Second}
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GH_TOKEN")
	}
	changed := false
	for _, key := range keys {
		p := strings.SplitN(key, "|", 3)
		run, err := fetchRun(client, token, p[0], p[1], p[2])
		if err != nil {
			log.Printf("github: runs of %s %s: %v (using cache)", p[0], p[1], err)
			continue
		}
		cache[key] = run
		changed = true
	}
	if changed {
		if err := writeJSON(cachePath, cache); err != nil {
			log.Printf("github: run cache not saved: %v", err)
		}
	}
	return cache
}

func fetchRun(c *http.Client, token, repo, workflow, branch string) (*WorkflowRun, error) {
	var runs struct {
		Runs []struct {
			ID        int64     `json:"id"`
			URL       string    `json:"html_url"`
			Created   time.Time `json:"created_at"`
			StartedAt time.Time `json:"run_started_at"`
			UpdatedAt time.Time `json:"updated_at"`
		} `json:"workflow_runs"`
	}
	q := url.Values{"status": {"success"}, "per_page": {"1"}, "branch": {branch}}
	if err := getJSON(c, token, fmt.Sprintf("https://api.github.com/repos/%s/actions/workflows/%s/runs?%s", repo, url.PathEscape(workflow), q.Encode()), &runs); err != nil {
		return nil, err
	}
	if len(runs.Runs) == 0 {
		return nil, errors.New("no successful runs")
	}
	r := runs.Runs[0]
	var jobs struct {
		Jobs []struct {
			Name        string    `json:"name"`
			Conclusion  string    `json:"conclusion"`
			StartedAt   time.Time `json:"started_at"`
			CompletedAt time.Time `json:"completed_at"`
		} `json:"jobs"`
	}
	if err := getJSON(c, token, fmt.Sprintf("https://api.github.com/repos/%s/actions/runs/%d/jobs", repo, r.ID), &jobs); err != nil {
		return nil, err
	}
	run := &WorkflowRun{URL: r.URL, Created: r.Created, Jobs: map[string]Job{}}
	var first, last time.Time
	for _, j := range jobs.Jobs {
		secs := 0
		if !j.StartedAt.IsZero() && !j.CompletedAt.IsZero() {
			secs = int(j.CompletedAt.Sub(j.StartedAt).Round(time.Second).Seconds())
			if first.IsZero() || j.StartedAt.Before(first) {
				first = j.StartedAt
			}
			if j.CompletedAt.After(last) {
				last = j.CompletedAt
			}
		}
		run.Jobs[j.Name] = Job{Seconds: secs, Conclusion: j.Conclusion}
	}
	if !first.IsZero() {
		run.Seconds = int(last.Sub(first).Round(time.Second).Seconds())
	}
	return run, nil
}

func getJSON(c *http.Client, token, u string, v any) error {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}
