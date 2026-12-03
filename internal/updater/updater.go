package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DefaultLatestReleaseURL = "https://api.github.com/repos/estevam96/dont-stop-headset/releases/latest"

// Result describes the outcome of a release update check.
type Result struct {
	UpdateAvailable bool
	CurrentVersion  string
	LatestVersion   string
	ReleaseURL      string
}

// Checker queries GitHub Releases for the latest available version.
type Checker struct {
	Endpoint string
	Client   *http.Client
}

// NewChecker returns a Checker configured for DontStopHeadset's GitHub repository.
func NewChecker() *Checker {
	return &Checker{
		Endpoint: DefaultLatestReleaseURL,
		Client:   &http.Client{Timeout: 8 * time.Second},
	}
}

type githubReleaseResponse struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// Check queries the configured endpoint and compares the latest tag against currentVersion.
func (c *Checker) Check(ctx context.Context, currentVersion string) (Result, error) {
	endpoint := strings.TrimSpace(c.Endpoint)
	if endpoint == "" {
		endpoint = DefaultLatestReleaseURL
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	uaVer := strings.TrimSpace(currentVersion)
	if uaVer == "" {
		uaVer = "dev"
	}
	req.Header.Set("User-Agent", "DontStopHeadset/"+uaVer)

	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("github releases API returned status %d", resp.StatusCode)
	}

	var payload githubReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Result{}, fmt.Errorf("decode release response: %w", err)
	}

	latest := normalizeDisplayVersion(payload.TagName)
	current := normalizeDisplayVersion(currentVersion)
	if latest == "" {
		return Result{}, fmt.Errorf("missing tag_name in release response")
	}

	return Result{
		UpdateAvailable: CompareVersions(currentVersion, payload.TagName) < 0,
		CurrentVersion:  current,
		LatestVersion:   latest,
		ReleaseURL:      strings.TrimSpace(payload.HTMLURL),
	}, nil
}

func normalizeDisplayVersion(v string) string {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" || trimmed == "dev" {
		return "dev"
	}
	return "v" + strings.TrimPrefix(trimmed, "v")
}

// CompareVersions compares two semver-like strings, returning -1 if a < b, 0 if a == b, or 1 if a > b.
func CompareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseVersion(raw string) [3]int {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" || s == "dev" {
		return [3]int{0, 0, 0}
	}
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}
