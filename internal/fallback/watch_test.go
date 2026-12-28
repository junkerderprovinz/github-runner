package fallback

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/junkerderprovinz/github-runner/internal/github"
)

type fakeRun struct {
	github.WorkflowRun
	status string
	jobs   []github.WorkflowJob
}

// fakeGitHub keeps runs, jobs and variables the way the REST API would
// report them.
type fakeGitHub struct {
	mu        sync.Mutex
	runs      map[string][]*fakeRun
	variables map[string]string
	failRepo  string
	left      int
	reset     time.Time
	calls     int
	jits      []string
	removed   []int64
	nextID    int64
}

func newFake() *fakeGitHub {
	return &fakeGitHub{runs: map[string][]*fakeRun{}, variables: map[string]string{}, left: -1}
}

func (f *fakeGitHub) addRun(repo, status, event, head string, jobs ...github.WorkflowJob) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	run := &fakeRun{WorkflowRun: github.WorkflowRun{ID: f.nextID, Event: event, HeadRepo: head}, status: status}
	for _, j := range jobs {
		f.nextID++
		j.ID, j.RunID = f.nextID, run.ID
		run.jobs = append(run.jobs, j)
	}
	f.runs[repo] = append(f.runs[repo], run)
}

func (f *fakeGitHub) clear() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs = map[string][]*fakeRun{}
}

func (f *fakeGitHub) Runs(_ context.Context, repo, status string) ([]github.WorkflowRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if repo == f.failRepo {
		return nil, &github.APIError{Status: 404}
	}
	var out []github.WorkflowRun
	for _, r := range f.runs[repo] {
		if r.status == status {
			out = append(out, r.WorkflowRun)
		}
	}
	return out, nil
}

func (f *fakeGitHub) Jobs(_ context.Context, repo string, run int64) ([]github.WorkflowJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	for _, r := range f.runs[repo] {
		if r.ID == run {
			return slices.Clone(r.jobs), nil
		}
	}
	return nil, &github.APIError{Status: 404}
}

func (f *fakeGitHub) Job(_ context.Context, repo string, id int64) (github.WorkflowJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	for _, r := range f.runs[repo] {
		for _, j := range r.jobs {
			if j.ID == id {
				return j, nil
			}
		}
	}
	return github.WorkflowJob{}, &github.APIError{Status: 404}
}

// take marks a queued job as picked up, as GitHub does once a runner takes it.
func (f *fakeGitHub) take(repo string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.runs[repo] {
		for i, j := range r.jobs {
			if j.Status == "queued" {
				r.jobs[i].Status = "in_progress"
				return j.Name
			}
		}
	}
	return ""
}

func (f *fakeGitHub) SetVariable(_ context.Context, repo, name, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if repo == f.failRepo {
		return &github.APIError{Status: 403, Need: "Variables: Read and write"}
	}
	f.variables[repo+" "+name] = value
	return nil
}

func (f *fakeGitHub) DeleteVariable(_ context.Context, repo, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if repo == f.failRepo {
		return &github.APIError{Status: 403, Need: "Variables: Read and write"}
	}
	delete(f.variables, repo+" "+name)
	return nil
}

func (f *fakeGitHub) JITConfig(_ context.Context, repo, name, label string) (github.JIT, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.nextID++
	f.jits = append(f.jits, repo+" "+label)
	return github.JIT{RunnerID: f.nextID, Config: fmt.Sprintf("jit-%d", f.nextID)}, nil
}

func (f *fakeGitHub) RemoveRunner(_ context.Context, _ string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, id)
	return nil
}

func (f *fakeGitHub) Budget() (int, time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.left, f.reset
}

func (f *fakeGitHub) variable(repo string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.variables[repo+" CI_RUNNER"]
}

func (f *fakeGitHub) jitCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.jits)
}

// fakeRunner stands in for run.sh --jitconfig. A runner takes the next
// queued job of its repository unless idle is set, and ends when its job is
// finished with finish.
type fakeRunner struct {
	gh     *fakeGitHub
	idle   bool
	fail   error
	mu     sync.Mutex
	active map[string]chan struct{}
	ran    []string
}

func (r *fakeRunner) RunJIT(ctx context.Context, repo, config string, started func(job string)) error {
	if r.fail != nil {
		return r.fail
	}
	r.mu.Lock()
	if r.active == nil {
		r.active = map[string]chan struct{}{}
	}
	if len(r.active) > 0 {
		r.mu.Unlock()
		return errors.New("a second runner started while one was running")
	}
	done := make(chan struct{})
	r.active[repo] = done
	r.ran = append(r.ran, repo+" "+config)
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.active, repo)
		r.mu.Unlock()
	}()
	if !r.idle {
		started(r.gh.take(repo))
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

func (r *fakeRunner) finish(repo string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	close(r.active[repo])
}

func (r *fakeRunner) runs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.ran)
}

var repos = []string{"you/site", "you/app", "you/tool"}

func newWatcher(gh *fakeGitHub, run *fakeRunner) (*Watcher, *strings.Builder) {
	log := &strings.Builder{}
	var mu sync.Mutex
	w := New(Config{Repos: repos, Label: "fallback", Variable: "CI_RUNNER", Busy: 18, Wait: 2 * time.Minute, Name: "GitHub-Runner"}, gh, run,
		func(format string, args ...any) {
			mu.Lock()
			defer mu.Unlock()
			fmt.Fprintf(log, format+"\n", args...)
		}, func(State) {})
	return w, log
}

func hosted(status string, n int, created time.Time) []github.WorkflowJob {
	jobs := make([]github.WorkflowJob, n)
	for i := range jobs {
		jobs[i] = github.WorkflowJob{Name: fmt.Sprintf("job %d", i), Status: status, Labels: []string{"ubuntu-latest"}, Created: created}
	}
	return jobs
}

func own(name string, created time.Time) github.WorkflowJob {
	return github.WorkflowJob{Name: name, Status: "queued", Labels: []string{"fallback"}, Created: created}
}

func TestDecide(t *testing.T) {
	c := Config{Busy: 18, Wait: 2 * time.Minute}
	tests := []struct {
		name     string
		fallback bool
		load     Load
		rested   bool
		want     bool
	}{
		{"seventeen busy jobs leave GitHub alone", false, Load{Busy: 17}, true, false},
		{"eighteen busy jobs switch over", false, Load{Busy: 18}, true, true},
		{"a wait of two minutes is still fine", false, Load{Wait: 2 * time.Minute}, true, false},
		{"a longer wait switches over", false, Load{Wait: 2*time.Minute + time.Second}, true, true},
		{"no switch while the fallback has jobs waiting", false, Load{Busy: 20, Queue: 2}, true, false},
		{"no switch right after switching back", false, Load{Busy: 20}, false, false},
		{"fifteen busy jobs keep the fallback", true, Load{Busy: 15}, true, true},
		{"fourteen busy jobs switch back", true, Load{Busy: 14}, true, false},
		{"a long wait keeps the fallback", true, Load{Busy: 3, Wait: 3 * time.Minute}, true, true},
		{"a full fallback queue switches back", true, Load{Busy: 20, Queue: 2}, true, false},
		{"one job waiting for the fallback is fine", true, Load{Busy: 20, Queue: 1}, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.decide(tt.fallback, tt.load, tt.rested); got != tt.want {
				t.Errorf("decide(%v, %+v, %v) = %v, want %v", tt.fallback, tt.load, tt.rested, got, tt.want)
			}
		})
	}
}

func TestBusyGitHubSetsTheVariableInEveryRepository(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		w, log := newWatcher(gh, &fakeRunner{gh: gh})
		gh.addRun("you/site", "in_progress", "push", "you/site", hosted("in_progress", 10, time.Now())...)
		gh.addRun("you/app", "in_progress", "push", "you/app", hosted("in_progress", 8, time.Now())...)

		w.poll(t.Context())

		for _, repo := range repos {
			if got := gh.variable(repo); got != "fallback" {
				t.Errorf("%s: CI_RUNNER = %q", repo, got)
			}
		}
		if st := w.State(); st.Mode != ModeFallback || st.Busy != 18 {
			t.Errorf("state = %+v", st)
		}
		if !strings.Contains(log.String(), "18 jobs run on GitHub") {
			t.Errorf("log:\n%s", log)
		}

		gh.clear()
		time.Sleep(3 * time.Minute)
		w.poll(t.Context())
		for _, repo := range repos {
			if got := gh.variable(repo); got != "" {
				t.Errorf("%s: CI_RUNNER = %q after the load went", repo, got)
			}
		}
		if st := w.State(); st.Mode != ModeGitHub {
			t.Errorf("mode = %s", st.Mode)
		}
	})
}

func TestALongWaitOnGitHubSwitchesOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		w, _ := newWatcher(gh, &fakeRunner{gh: gh})
		gh.addRun("you/tool", "queued", "push", "you/tool", hosted("queued", 1, time.Now())...)
		time.Sleep(3 * time.Minute)

		w.poll(t.Context())

		if st := w.State(); st.Mode != ModeFallback || st.Wait != 180 {
			t.Errorf("state = %+v", st)
		}
	})
}

func TestTheFirstLookClearsAVariableLeftBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		gh.variables["you/app CI_RUNNER"] = "fallback"
		w, _ := newWatcher(gh, &fakeRunner{gh: gh})

		w.poll(t.Context())

		if got := gh.variable("you/app"); got != "" {
			t.Errorf("CI_RUNNER = %q", got)
		}
	})
}

func TestFallbackJobsDoNotCountAsLoad(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		w, _ := newWatcher(gh, &fakeRunner{gh: gh, idle: true})
		jobs := make([]github.WorkflowJob, 20)
		for i := range jobs {
			jobs[i] = own(fmt.Sprintf("job %d", i), time.Now())
		}
		gh.addRun("you/site", "queued", "push", "you/site", jobs...)
		time.Sleep(10 * time.Minute)

		w.poll(t.Context())

		if st := w.State(); st.Mode != ModeGitHub || st.Busy != 0 || st.Wait != 0 || st.Queue != 19 {
			t.Errorf("state = %+v", st)
		}
	})
}

func TestOneFallbackJobRunsAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		run := &fakeRunner{gh: gh}
		w, _ := newWatcher(gh, run)
		start := time.Now()
		gh.addRun("you/app", "queued", "push", "you/app", own("newer", start.Add(time.Second)))
		gh.addRun("you/site", "queued", "pull_request", "you/site", own("older", start))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go w.Run(ctx)
		synctest.Wait()

		if got := run.runs(); len(got) != 1 || !strings.HasPrefix(got[0], "you/site jit-") {
			t.Fatalf("runners: %v", got)
		}
		if st := w.State(); st.Slot == nil || st.Slot.Repo != "you/site" || st.Slot.Job != "older" || st.Queue != 1 {
			t.Errorf("slot = %+v, queue %d", st.Slot, st.Queue)
		}

		time.Sleep(3 * time.Minute)
		synctest.Wait()
		if got := run.runs(); len(got) != 1 {
			t.Fatalf("a second runner started during the next look: %v", got)
		}

		run.finish("you/site")
		synctest.Wait()

		if got := run.runs(); len(got) != 2 || !strings.HasPrefix(got[1], "you/app jit-") {
			t.Fatalf("runners: %v", got)
		}
		cancel()
		synctest.Wait()
	})
}

func TestJobsFromForksGetNoRunner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		run := &fakeRunner{gh: gh}
		w, _ := newWatcher(gh, run)
		gh.addRun("you/site", "queued", "pull_request", "stranger/site", own("test", time.Now()))
		gh.addRun("you/app", "queued", "pull_request_target", "you/app", own("test", time.Now()))
		gh.addRun("you/tool", "queued", "issue_comment", "you/tool", own("test", time.Now()))

		w.poll(t.Context())
		synctest.Wait()

		if n := gh.jitCount(); n != 0 {
			t.Errorf("%d runners were registered: %v", n, gh.jits)
		}
		if st := w.State(); st.Queue != 0 {
			t.Errorf("queue = %d", st.Queue)
		}
	})
}

func TestAJobGoneBeforeItsTurnGetsNoRunner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		run := &fakeRunner{gh: gh}
		w, _ := newWatcher(gh, run)
		gh.addRun("you/site", "queued", "push", "you/site", own("test", time.Now()))
		w.mu.Lock()
		w.queue = []waiting{{repo: "you/site", id: 999}}
		w.mu.Unlock()

		w.dispatch(t.Context())

		if n := gh.jitCount(); n != 0 {
			t.Errorf("%d runners were registered", n)
		}
	})
}

func TestARunnerWithoutAJobIsStoppedAndRemoved(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		run := &fakeRunner{gh: gh, idle: true}
		w, log := newWatcher(gh, run)
		gh.addRun("you/site", "queued", "push", "you/site", own("test", time.Now()))

		w.poll(t.Context())
		synctest.Wait()
		if st := w.State(); st.Slot == nil {
			t.Fatal("no runner started")
		}

		time.Sleep(w.idle + time.Second)
		synctest.Wait()

		if st := w.State(); st.Slot != nil {
			t.Errorf("slot = %+v", st.Slot)
		}
		gh.mu.Lock()
		removed := slices.Clone(gh.removed)
		gh.mu.Unlock()
		if len(removed) != 1 {
			t.Errorf("removed runners: %v", removed)
		}
		if !strings.Contains(log.String(), "got no job") {
			t.Errorf("log:\n%s", log)
		}
	})
}

func TestARunnerThatCannotStartSaysWhy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		w, log := newWatcher(gh, &fakeRunner{gh: gh, fail: errors.New("the disk is full")})
		gh.addRun("you/site", "queued", "push", "you/site", own("test", time.Now()))

		w.poll(t.Context())
		w.slots.Wait()

		if !strings.Contains(log.String(), "the disk is full") {
			t.Errorf("log:\n%s", log)
		}
	})
}

func TestStoppingClearsTheVariable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		w, _ := newWatcher(gh, &fakeRunner{gh: gh})
		gh.addRun("you/site", "in_progress", "push", "you/site", hosted("in_progress", 18, time.Now())...)
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			w.Run(ctx)
			close(done)
		}()
		synctest.Wait()
		if got := gh.variable("you/site"); got != "fallback" {
			t.Fatalf("CI_RUNNER = %q", got)
		}

		cancel()
		<-done

		for _, repo := range repos {
			if got := gh.variable(repo); got != "" {
				t.Errorf("%s: CI_RUNNER = %q after the stop", repo, got)
			}
		}
	})
}

func TestARepositoryThatFailsDoesNotStopTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		gh.failRepo = "you/app"
		w, _ := newWatcher(gh, &fakeRunner{gh: gh})
		gh.addRun("you/site", "in_progress", "push", "you/site", hosted("in_progress", 18, time.Now())...)

		w.poll(t.Context())

		if got := gh.variable("you/tool"); got != "fallback" {
			t.Errorf("CI_RUNNER of you/tool = %q", got)
		}
		st := w.State()
		if st.Mode != ModeFallback || !strings.Contains(st.Error, "you/app") {
			t.Errorf("state = %+v", st)
		}
	})
}

func TestTheLookWaitsWhenTheRateLimitRunsLow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gh := newFake()
		gh.left, gh.reset = 100, time.Now().Add(20*time.Minute)
		w, _ := newWatcher(gh, &fakeRunner{gh: gh})
		for _, repo := range repos {
			w.applied[repo] = ModeGitHub
		}

		w.poll(t.Context())

		if gh.calls != 0 {
			t.Errorf("%d requests made", gh.calls)
		}
		if st := w.State(); !strings.Contains(st.Error, "rate limit") {
			t.Errorf("error = %q", st.Error)
		}
	})
}
