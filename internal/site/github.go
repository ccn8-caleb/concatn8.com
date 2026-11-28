package site

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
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
