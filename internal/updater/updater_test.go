package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.0.1", "0.1.0", -1},
		{"v0.1.0", "0.1.0", 0},
		{"1.2.3", "1.2.2", 1},
		{"dev", "0.0.1", -1},
		{"0.1.0-rc1", "0.1.0", 0},
		{"v0.0.2", "v0.0.10", -1},
	}

	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestChecker_Check(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"tag_name":"0.2.0","html_url":"https://github.com/estevam96/dont-stop-headset/releases/tag/0.2.0"}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	checker := &Checker{
		Endpoint: srv.URL + "/latest",
		Client:   srv.Client(),
	}

	res, err := checker.Check(context.Background(), "0.0.1")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !res.UpdateAvailable || res.LatestVersion != "v0.2.0" || res.CurrentVersion != "v0.0.1" {
		t.Fatalf("unexpected update result: %+v", res)
	}

	upToDate, err := checker.Check(context.Background(), "v0.2.0")
	if err != nil {
		t.Fatalf("Check up-to-date failed: %v", err)
	}
	if upToDate.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable=false, got %+v", upToDate)
	}

	errChecker := &Checker{
		Endpoint: srv.URL + "/boom",
		Client:   srv.Client(),
	}
	if _, err := errChecker.Check(context.Background(), "0.0.1"); err == nil {
		t.Fatal("expected error on HTTP 500")
	}
}
