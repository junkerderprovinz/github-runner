// Package github talks to the GitHub REST API for runner tokens and for the
// job a runner is working on.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrNoToken = errors.New("there is no access token yet. Paste one in the web interface")

// APIError is a refusal from GitHub. Its text is meant for people. Need names
// the permission a 403 lacks, where that is not managing runners.
type APIError struct {
	Status int
	Need   string
}

func (e *APIError) Error() string {
	if e.Status == http.StatusForbidden && e.Need != "" {
		return "the token may not do this here (403). It needs " + e.Need + " on this repository"
	}
	switch e.Status {
	case http.StatusUnauthorized:
		return "the access token was rejected (401)"
	case http.StatusForbidden:
		return "the token cannot manage runners here (403). It needs administration rights on this repository"
	case http.StatusNotFound:
		return "GitHub cannot find this repository, or the token has no access to it (404)"
	}
	return fmt.Sprintf("GitHub answered %d", e.Status)
}

type Client struct {
	API   string
	Token func() string
	HTTP  *http.Client

	mu    sync.Mutex
	cache map[string]cached
	left  int
	reset time.Time
}

// cached is the last answer to a GET. GitHub does not count a 304 against
// the rate limit, so asking again with its ETag is free while nothing
// changed.
type cached struct {
	etag string
	body []byte
	used time.Time
}

func New(api string, token func() string) *Client {
	return &Client{API: strings.TrimSuffix(api, "/"), Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}, left: -1}
}

// Budget is what the last answer said about the rate limit: the requests
// left, -1 before the first one, and when the count starts again.
func (c *Client) Budget() (int, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.left, c.reset
}

// RunnerToken asks for a short-lived registration or removal token; kind is
// "registration" or "remove".
func (c *Client) RunnerToken(ctx context.Context, repo, kind string) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	if err := c.send(ctx, http.MethodPost, "/repos/"+repo+"/actions/runners/"+kind+"-token", nil, &out, ""); err != nil {
		return "", err
	}
	return out.Token, nil
}

// Run is what GitHub knows about the job a runner works on.
type Run struct {
	Workflow string
	Branch   string
	URL      string
}

// ActiveJob finds the in-progress job that runner picked up in repo. Found is
// false while GitHub does not list it yet.
// FindJob looks for the job a runner ran under the given name around the
// given start. The run list is not filtered by status, because GitHub reports
// a run as in progress only after a short delay, and the job may be over by then.
func (c *Client) FindJob(ctx context.Context, repo, runner, job string, started time.Time) (run Run, found bool, err error) {
	var runs struct {
		Runs []struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Branch string `json:"head_branch"`
		} `json:"workflow_runs"`
	}
	if err := c.send(ctx, http.MethodGet, "/repos/"+repo+"/actions/runs?per_page=10", nil, &runs, ""); err != nil {
		return Run{}, false, err
	}
	for _, r := range runs.Runs {
		var jobs struct {
			Jobs []struct {
				Name    string    `json:"name"`
				Runner  string    `json:"runner_name"`
				Started time.Time `json:"started_at"`
				URL     string    `json:"html_url"`
			} `json:"jobs"`
		}
		if err := c.send(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/actions/runs/%d/jobs?per_page=100", repo, r.ID), nil, &jobs, ""); err != nil {
			return Run{}, false, err
		}
		for _, j := range jobs.Jobs {
			if j.Runner == runner && j.Name == job && j.Started.Sub(started).Abs() < 2*time.Minute {
				return Run{Workflow: r.Name, Branch: r.Branch, URL: j.URL}, true, nil
			}
		}
	}
	return Run{}, false, nil
}

// WorkflowRun is a run as the fallback needs it: what started it, and from
// which repository the code comes.
type WorkflowRun struct {
	ID       int64
	Event    string
	HeadRepo string
}

// Runs lists the runs of repo with the given status, the newest hundred.
func (c *Client) Runs(ctx context.Context, repo, status string) ([]WorkflowRun, error) {
	var out struct {
		Runs []struct {
			ID       int64  `json:"id"`
			Event    string `json:"event"`
			HeadRepo struct {
				FullName string `json:"full_name"`
			} `json:"head_repository"`
		} `json:"workflow_runs"`
	}
	path := "/repos/" + repo + "/actions/runs?status=" + url.QueryEscape(status) + "&per_page=100"
	if err := c.send(ctx, http.MethodGet, path, nil, &out, "Actions: Read"); err != nil {
		return nil, err
	}
	runs := make([]WorkflowRun, len(out.Runs))
	for i, r := range out.Runs {
		runs[i] = WorkflowRun{ID: r.ID, Event: r.Event, HeadRepo: r.HeadRepo.FullName}
	}
	return runs, nil
}

type WorkflowJob struct {
	ID      int64     `json:"id"`
	RunID   int64     `json:"run_id"`
	Name    string    `json:"name"`
	Status  string    `json:"status"`
	Labels  []string  `json:"labels"`
	Created time.Time `json:"created_at"`
}

// Jobs lists the jobs of a run, up to a hundred.
func (c *Client) Jobs(ctx context.Context, repo string, run int64) ([]WorkflowJob, error) {
	var out struct {
		Jobs []WorkflowJob `json:"jobs"`
	}
	path := fmt.Sprintf("/repos/%s/actions/runs/%d/jobs?per_page=100", repo, run)
	if err := c.send(ctx, http.MethodGet, path, nil, &out, "Actions: Read"); err != nil {
		return nil, err
	}
	return out.Jobs, nil
}

func (c *Client) Job(ctx context.Context, repo string, id int64) (WorkflowJob, error) {
	var job WorkflowJob
	err := c.send(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/actions/jobs/%d", repo, id), nil, &job, "Actions: Read")
	return job, err
}

const variablesNeed = "Variables: Read and write"

// SetVariable sets an Actions variable of repo, creating it if need be.
func (c *Client) SetVariable(ctx context.Context, repo, name, value string) error {
	v := map[string]string{"name": name, "value": value}
	err := c.send(ctx, http.MethodPatch, "/repos/"+repo+"/actions/variables/"+name, v, nil, variablesNeed)
	if apiErr := (*APIError)(nil); errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		err = c.send(ctx, http.MethodPost, "/repos/"+repo+"/actions/variables", v, nil, variablesNeed)
	}
	return err
}

// DeleteVariable removes an Actions variable of repo. One that is not there
// is no error.
func (c *Client) DeleteVariable(ctx context.Context, repo, name string) error {
	return gone(c.send(ctx, http.MethodDelete, "/repos/"+repo+"/actions/variables/"+name, nil, nil, variablesNeed))
}

// JIT is a just-in-time runner: registered for one job and removed by GitHub
// once that job is done.
type JIT struct {
	RunnerID int64
	Config   string
}

// JITConfig registers a just-in-time runner in repo's default runner group.
func (c *Client) JITConfig(ctx context.Context, repo, name, label string) (JIT, error) {
	in := struct {
		Name   string   `json:"name"`
		Group  int      `json:"runner_group_id"`
		Labels []string `json:"labels"`
	}{name, 1, []string{label}}
	var out struct {
		Runner struct {
			ID int64 `json:"id"`
		} `json:"runner"`
		Config string `json:"encoded_jit_config"`
	}
	if err := c.send(ctx, http.MethodPost, "/repos/"+repo+"/actions/runners/generate-jitconfig", in, &out, ""); err != nil {
		return JIT{}, err
	}
	return JIT{RunnerID: out.Runner.ID, Config: out.Config}, nil
}

// RemoveRunner removes a runner registration. One that is gone already is no
// error.
func (c *Client) RemoveRunner(ctx context.Context, repo string, id int64) error {
	return gone(c.send(ctx, http.MethodDelete, fmt.Sprintf("/repos/%s/actions/runners/%d", repo, id), nil, nil, ""))
}

func gone(err error) error {
	if apiErr := (*APIError)(nil); errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// send makes one request. in, if not nil, goes out as JSON, and out may be
// nil for answers without a body.
func (c *Client) send(ctx context.Context, method, path string, in, out any, need string) error {
	token := c.Token()
	if token == "" {
		return ErrNoToken
	}
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.API+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	var old cached
	if method == http.MethodGet {
		c.mu.Lock()
		old = c.cache[path]
		c.mu.Unlock()
		if old.etag != "" {
			req.Header.Set("If-None-Match", old.etag)
		}
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return fmt.Errorf("GitHub cannot be reached: %w", err)
	}
	defer resp.Body.Close()
	c.count(resp.Header)
	var data []byte
	switch {
	case resp.StatusCode == http.StatusNotModified && old.etag != "":
		data = old.body
		c.remember(path, old)
	case resp.StatusCode/100 != 2:
		return &APIError{Status: resp.StatusCode, Need: need}
	default:
		if data, err = io.ReadAll(resp.Body); err != nil {
			return fmt.Errorf("GitHub cannot be reached: %w", err)
		}
		if etag := resp.Header.Get("ETag"); method == http.MethodGet && etag != "" {
			c.remember(path, cached{etag: etag, body: data})
		}
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func (c *Client) count(h http.Header) {
	left, err := strconv.Atoi(h.Get("X-RateLimit-Remaining"))
	if err != nil {
		return
	}
	reset, _ := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64)
	c.mu.Lock()
	c.left, c.reset = left, time.Unix(reset, 0)
	c.mu.Unlock()
}

// remember keeps an answer for its ETag. The job lists of finished runs are
// asked for once and never again, so old entries are dropped now and then.
func (c *Client) remember(path string, e cached) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache == nil {
		c.cache = map[string]cached{}
	}
	e.used = time.Now()
	c.cache[path] = e
	if len(c.cache) > 1000 {
		for p, old := range c.cache {
			if time.Since(old.used) > time.Hour {
				delete(c.cache, p)
			}
		}
	}
}
