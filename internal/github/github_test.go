package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRunnerTokenSendsTheAccessToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/you/website/actions/runners/registration-token" {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer github_pat_x" {
			t.Errorf("Authorization = %q", got)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"token":"REG"}`))
	}))
	defer srv.Close()

	got, err := New(srv.URL, func() string { return "github_pat_x" }).RunnerToken(context.Background(), "you/website", "registration")
	if err != nil || got != "REG" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRefusalsSayWhatIsWrong(t *testing.T) {
	tests := []struct {
		status int
		want   string
	}{
		{401, "the access token was rejected (401)"},
		{403, "the token cannot manage runners here (403). It needs administration rights on this repository"},
		{404, "GitHub cannot find this repository, or the token has no access to it (404)"},
		{502, "GitHub answered 502"},
	}
	for _, tt := range tests {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tt.status)
		}))
		_, err := New(srv.URL, func() string { return "x" }).RunnerToken(context.Background(), "you/website", "registration")
		srv.Close()
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != tt.status || err.Error() != tt.want {
			t.Errorf("status %d: got %v", tt.status, err)
		}
	}
}

func TestNoTokenAsksNothing(t *testing.T) {
	_, err := New("http://127.0.0.1:1", func() string { return "" }).RunnerToken(context.Background(), "you/website", "remove")
	if !errors.Is(err, ErrNoToken) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindJobLooksAtEveryRecentRun(t *testing.T) {
	started := time.Date(2026, 11, 25, 11, 28, 30, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/repos/you/website/actions/runs":
			if r.URL.Query().Get("status") != "" {
				t.Errorf("the run list is filtered: %s", r.URL)
			}
			w.Write([]byte(`{"workflow_runs":[{"id":3,"name":"Demo","head_branch":"dev"},{"id":4,"name":"Old","head_branch":"main"}]}`))
		case r.URL.Path == "/repos/you/website/actions/runs/3/jobs":
			w.Write([]byte(`{"jobs":[{"name":"lint","runner_name":"other","started_at":"2026-11-25T11:28:30Z"},{"name":"lint","runner_name":"GitHub-Runner","status":"completed","started_at":"2026-11-25T11:28:31Z","html_url":"https://github.com/you/website/actions/runs/3/job/7"}]}`))
		case r.URL.Path == "/repos/you/website/actions/runs/4/jobs":
			w.Write([]byte(`{"jobs":[{"name":"lint","runner_name":"GitHub-Runner","started_at":"2026-11-25T09:00:00Z"}]}`))
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	}))
	defer srv.Close()

	run, found, err := New(srv.URL, func() string { return "x" }).FindJob(context.Background(), "you/website", "GitHub-Runner", "lint", started)
	if err != nil || !found {
		t.Fatalf("found %v, err %v", found, err)
	}
	if run.Workflow != "Demo" || run.Branch != "dev" || !strings.HasSuffix(run.URL, "/job/7") {
		t.Errorf("run = %+v", run)
	}
}

func TestRunsAsksAgainWithTheETag(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/you/site/actions/runs" || r.URL.Query().Get("status") != "queued" {
			t.Errorf("unexpected %s", r.URL)
		}
		asked = append(asked, r.Header.Get("If-None-Match"))
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write([]byte(`{"total_count":1,"workflow_runs":[{"id":5,"event":"pull_request","head_repository":{"full_name":"stranger/site"}}]}`))
	}))
	defer srv.Close()

	c := New(srv.URL, func() string { return "x" })
	for range 2 {
		runs, err := c.Runs(context.Background(), "you/site", "queued")
		if err != nil {
			t.Fatal(err)
		}
		if len(runs) != 1 || runs[0] != (WorkflowRun{ID: 5, Event: "pull_request", HeadRepo: "stranger/site"}) {
			t.Fatalf("runs = %+v", runs)
		}
	}
	if len(asked) != 2 || asked[0] != "" || asked[1] != `"v1"` {
		t.Errorf("If-None-Match sent: %q", asked)
	}
}

func TestJobsCarryTheirLabels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/you/site/actions/runs/5/jobs" {
			t.Errorf("unexpected %s", r.URL)
		}
		w.Write([]byte(`{"jobs":[{"id":9,"run_id":5,"name":"test","status":"queued","labels":["fallback"],"created_at":"2026-12-01T10:00:00Z"}]}`))
	}))
	defer srv.Close()

	jobs, err := New(srv.URL, func() string { return "x" }).Jobs(context.Background(), "you/site", 5)
	if err != nil {
		t.Fatal(err)
	}
	want := WorkflowJob{ID: 9, RunID: 5, Name: "test", Status: "queued", Labels: []string{"fallback"}, Created: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	if len(jobs) != 1 || jobs[0].ID != want.ID || jobs[0].Name != want.Name || jobs[0].Status != want.Status ||
		!jobs[0].Created.Equal(want.Created) || strings.Join(jobs[0].Labels, ",") != "fallback" || jobs[0].RunID != 5 {
		t.Errorf("jobs = %+v", jobs)
	}
}

func TestSetVariableCreatesItWhenMissing(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		if r.Method == http.MethodPatch {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	if err := New(srv.URL, func() string { return "x" }).SetVariable(context.Background(), "you/site", "CI_RUNNER", "fallback"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`PATCH /repos/you/site/actions/variables/CI_RUNNER {"name":"CI_RUNNER","value":"fallback"}`,
		`POST /repos/you/site/actions/variables {"name":"CI_RUNNER","value":"fallback"}`,
	}
	if strings.Join(calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s", strings.Join(calls, "\n"))
	}
}

func TestDeletingAMissingVariableIsFine(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/repos/you/site/actions/variables/CI_RUNNER" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if err := New(srv.URL, func() string { return "x" }).DeleteVariable(context.Background(), "you/site", "CI_RUNNER"); err != nil {
		t.Fatal(err)
	}
}

func TestAVariableRefusalNamesThePermission(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	err := New(srv.URL, func() string { return "x" }).DeleteVariable(context.Background(), "you/site", "CI_RUNNER")
	if err == nil || err.Error() != "the token may not do this here (403). It needs Variables: Read and write on this repository" {
		t.Errorf("err = %v", err)
	}
}

func TestJITConfigRegistersOneRunner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.URL.Path != "/repos/you/site/actions/runners/generate-jitconfig" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		if string(body) != `{"name":"GitHub-Runner-1","runner_group_id":1,"labels":["fallback"]}` {
			t.Errorf("body = %s", body)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"runner":{"id":77,"name":"GitHub-Runner-1"},"encoded_jit_config":"abc"}`))
	}))
	defer srv.Close()

	jit, err := New(srv.URL, func() string { return "x" }).JITConfig(context.Background(), "you/site", "GitHub-Runner-1", "fallback")
	if err != nil || jit != (JIT{RunnerID: 77, Config: "abc"}) {
		t.Fatalf("jit = %+v, err %v", jit, err)
	}
}

func TestRemovingAGoneRunnerIsFine(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/repos/you/site/actions/runners/77" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if err := New(srv.URL, func() string { return "x" }).RemoveRunner(context.Background(), "you/site", 77); err != nil {
		t.Fatal(err)
	}
}

func TestBudgetFollowsTheRateLimitHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "412")
		w.Header().Set("X-RateLimit-Reset", "1765900000")
		w.Write([]byte(`{"jobs":[]}`))
	}))
	defer srv.Close()

	c := New(srv.URL, func() string { return "x" })
	if _, err := c.Jobs(context.Background(), "you/site", 1); err != nil {
		t.Fatal(err)
	}
	left, reset := c.Budget()
	if left != 412 || !reset.Equal(time.Unix(1765900000, 0)) {
		t.Errorf("budget = %d until %v", left, reset)
	}
}
