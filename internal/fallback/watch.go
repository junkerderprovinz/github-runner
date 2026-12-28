// Package fallback lends the server to public repositories while GitHub's
// hosted runners are all taken. Then it sets an Actions variable that their
// workflows read in runs-on, and gives each trusted job with the fallback
// label a just-in-time runner, one at a time.
package fallback

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/junkerderprovinz/github-runner/internal/github"
)

type Config struct {
	Repos    []string
	Label    string
	Variable string
	// Busy is how many hosted jobs at once count as full, Wait how long a job
	// may wait for a hosted runner.
	Busy int
	Wait time.Duration
	// Name is the start of the runners' names, the time makes each one unique.
	Name string
}

// Load is what one look at the repositories found.
type Load struct {
	// Busy counts the jobs running on hosted runners, Wait is the longest
	// any job has been waiting for one.
	Busy int
	Wait time.Duration
	// Queue counts the trusted jobs waiting for the fallback runner.
	Queue int
}

// backlog is how many jobs may wait for the fallback runner before no more
// are sent to it. Its single slot works through them one by one, so beyond
// that a job is better off waiting for GitHub.
const backlog = 2

// decide says whether jobs should go to the fallback runner. Once there, it
// takes a clearly smaller load to go back, so the variable does not flip
// with every job that ends. rested is false for a while after going back,
// for the same reason.
func (c Config) decide(fallback bool, l Load, rested bool) bool {
	if l.Queue >= backlog {
		return false
	}
	if fallback {
		return l.Busy > c.Busy-4 || l.Wait > c.Wait
	}
	return rested && (l.Busy >= c.Busy || l.Wait > c.Wait)
}

type GitHub interface {
	Runs(ctx context.Context, repo, status string) ([]github.WorkflowRun, error)
	Jobs(ctx context.Context, repo string, run int64) ([]github.WorkflowJob, error)
	Job(ctx context.Context, repo string, id int64) (github.WorkflowJob, error)
	SetVariable(ctx context.Context, repo, name, value string) error
	DeleteVariable(ctx context.Context, repo, name string) error
	JITConfig(ctx context.Context, repo, name, label string) (github.JIT, error)
	RemoveRunner(ctx context.Context, repo string, id int64) error
	Budget() (int, time.Time)
}

// Runner runs a just-in-time runner until it ends. started gets the name of
// the job once the runner has taken one.
type Runner interface {
	RunJIT(ctx context.Context, repo, config string, started func(job string)) error
}

type Mode string

const (
	ModeGitHub   Mode = "github"
	ModeFallback Mode = "fallback"
)

// State is what the web interface shows.
type State struct {
	Mode     Mode      `json:"mode"`
	Since    time.Time `json:"since"`
	Label    string    `json:"label"`
	Repos    int       `json:"repos"`
	Busy     int       `json:"busy"`
	Wait     int       `json:"wait"`
	Queue    int       `json:"queue"`
	Slot     *Slot     `json:"slot,omitempty"`
	LastLook time.Time `json:"lastLook,omitzero"`
	Error    string    `json:"error,omitempty"`
}

// Slot is the job on the fallback runner. Job stays empty until the runner
// has taken one.
type Slot struct {
	Repo  string    `json:"repo"`
	Job   string    `json:"job,omitempty"`
	Since time.Time `json:"since"`
}

type waiting struct {
	repo    string
	id      int64
	created time.Time
}

type Watcher struct {
	cfg  Config
	gh   GitHub
	run  Runner
	say  func(format string, args ...any)
	emit func(State)

	interval time.Duration
	rest     time.Duration
	idle     time.Duration
	reserve  int

	freed chan struct{}
	slots sync.WaitGroup

	mu    sync.Mutex
	state State
	// applied is the mode each repository's variable was last brought in
	// line with. It starts empty, since a crash can have left the variable
	// behind.
	applied map[string]Mode
	queue   []waiting
	backAt  time.Time
}

func New(cfg Config, gh GitHub, run Runner, say func(string, ...any), emit func(State)) *Watcher {
	return &Watcher{
		cfg: cfg, gh: gh, run: run, say: say, emit: emit,
		interval: 150 * time.Second, rest: 10 * time.Minute, idle: 5 * time.Minute, reserve: 500,
		freed:   make(chan struct{}, 1),
		state:   State{Mode: ModeGitHub, Since: time.Now(), Label: cfg.Label, Repos: len(cfg.Repos)},
		applied: map[string]Mode{},
	}
}

func (w *Watcher) State() State {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.view()
}

// view copies the state. The caller holds w.mu.
func (w *Watcher) view() State {
	st := w.state
	if st.Slot != nil {
		slot := *st.Slot
		st.Slot = &slot
	}
	return st
}

func (w *Watcher) update(fn func(*State)) {
	w.mu.Lock()
	fn(&w.state)
	st := w.view()
	w.mu.Unlock()
	w.emit(st)
}

// Run looks at the repositories until ctx ends. Then it removes the variable
// everywhere, so no job waits for a runner that is gone, and stops the
// fallback runner.
func (w *Watcher) Run(ctx context.Context) {
	w.say("Fallback for %d public repositories: jobs go to the label %s when GitHub is busy.", len(w.cfg.Repos), w.cfg.Label)
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			w.shutdown()
			return
		case <-t.C:
			w.poll(ctx)
			t.Reset(w.interval)
		case <-w.freed:
			w.dispatch(ctx)
		}
	}
}

func (w *Watcher) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	w.mu.Lock()
	w.state.Mode = ModeGitHub
	w.mu.Unlock()
	w.apply(ctx)
	w.slots.Wait()
}

// poll looks at the load, switches the variable if need be and starts a
// runner for the next job waiting for one.
func (w *Watcher) poll(ctx context.Context) {
	if left, reset := w.gh.Budget(); left >= 0 && left < w.reserve && time.Now().Before(reset) {
		w.update(func(st *State) {
			st.Error = fmt.Sprintf("Only %d API requests are left. The next look waits until the rate limit resets at %s.", left, reset.Format("15:04"))
		})
		w.apply(ctx)
		return
	}
	load, queue, failed := w.look(ctx)
	now := time.Now()
	w.mu.Lock()
	was := w.state.Mode == ModeFallback
	fallback := w.cfg.decide(was, load, now.Sub(w.backAt) >= w.rest)
	w.queue = queue
	w.mu.Unlock()

	switch {
	case fallback && !was && load.Wait > w.cfg.Wait:
		w.say("A job has waited %s for GitHub. Jobs go to the label %s now.", load.Wait.Round(time.Second), w.cfg.Label)
	case fallback && !was:
		w.say("%d jobs run on GitHub. Jobs go to the label %s now.", load.Busy, w.cfg.Label)
	case !fallback && was && load.Queue >= backlog:
		w.say("%d jobs wait for the fallback runner already. New jobs stay on GitHub.", load.Queue)
	case !fallback && was:
		w.say("GitHub has room again, %d jobs run there. New jobs stay on GitHub.", load.Busy)
	}
	w.update(func(st *State) {
		if fallback != was {
			st.Since = now
			if !fallback {
				w.backAt = now
			}
		}
		st.Mode = ModeGitHub
		if fallback {
			st.Mode = ModeFallback
		}
		st.Busy, st.Wait, st.Queue = load.Busy, int(load.Wait.Seconds()), load.Queue
		st.LastLook = now
		st.Error = ""
		if len(failed) > 0 {
			st.Error = "Could not look at " + strings.Join(failed, "; ") + "."
		}
	})
	w.apply(ctx)
	w.dispatch(ctx)
}

// look counts the jobs of every repository. Jobs with the fallback label
// never count as load: they wait for the server, not for GitHub.
func (w *Watcher) look(ctx context.Context) (Load, []waiting, []string) {
	var load Load
	var queue []waiting
	var failed []string
	now := time.Now()
	for _, repo := range w.cfg.Repos {
		for _, status := range []string{"in_progress", "queued"} {
			runs, err := w.gh.Runs(ctx, repo, status)
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s: %v", repo, err))
				break
			}
			for _, run := range runs {
				jobs, err := w.gh.Jobs(ctx, repo, run.ID)
				if err != nil {
					failed = append(failed, fmt.Sprintf("%s: %v", repo, err))
					continue
				}
				for _, j := range jobs {
					switch {
					case slices.Contains(j.Labels, w.cfg.Label):
						if j.Status == "queued" && Trusted(run.Event, repo, run.HeadRepo) {
							queue = append(queue, waiting{repo: repo, id: j.ID, created: j.Created})
						}
					case j.Status == "in_progress":
						load.Busy++
					case j.Status == "queued":
						load.Wait = max(load.Wait, now.Sub(j.Created))
					}
				}
			}
		}
	}
	slices.SortStableFunc(queue, func(a, b waiting) int { return a.created.Compare(b.created) })
	load.Queue = len(queue)
	return load, queue, failed
}

// apply brings the variable of every repository in line with the mode. A
// repository that refuses is tried again at the next look.
func (w *Watcher) apply(ctx context.Context) {
	w.mu.Lock()
	mode := w.state.Mode
	var todo []string
	for _, repo := range w.cfg.Repos {
		if w.applied[repo] != mode {
			todo = append(todo, repo)
		}
	}
	w.mu.Unlock()
	var failed []string
	for _, repo := range todo {
		var err error
		if mode == ModeFallback {
			err = w.gh.SetVariable(ctx, repo, w.cfg.Variable, w.cfg.Label)
		} else {
			err = w.gh.DeleteVariable(ctx, repo, w.cfg.Variable)
		}
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", repo, err))
			continue
		}
		w.mu.Lock()
		w.applied[repo] = mode
		w.mu.Unlock()
	}
	if len(failed) == 0 {
		return
	}
	msg := fmt.Sprintf("%s could not be changed in %s.", w.cfg.Variable, strings.Join(failed, "; "))
	w.say("%s", msg)
	w.update(func(st *State) {
		if st.Error != "" {
			msg = st.Error + " " + msg
		}
		st.Error = msg
	})
}

// dispatch starts a runner for the oldest waiting job, unless one runs
// already. The queue can be a few minutes old, so each job is checked again
// first.
func (w *Watcher) dispatch(ctx context.Context) {
	for {
		w.mu.Lock()
		if w.state.Slot != nil || len(w.queue) == 0 {
			w.mu.Unlock()
			return
		}
		next := w.queue[0]
		w.queue = w.queue[1:]
		left := len(w.queue)
		w.mu.Unlock()

		job, err := w.gh.Job(ctx, next.repo, next.id)
		if err != nil || job.Status != "queued" {
			continue
		}
		name := fmt.Sprintf("%s-%s-%d", w.cfg.Name, w.cfg.Label, time.Now().Unix())
		jit, err := w.gh.JITConfig(ctx, next.repo, name, w.cfg.Label)
		if err != nil {
			w.say("%s: no fallback runner could be registered: %v.", next.repo, err)
			return
		}
		slotCtx, cancel := context.WithCancel(ctx)
		w.update(func(st *State) {
			st.Slot = &Slot{Repo: next.repo, Since: time.Now()}
			st.Queue = left
		})
		w.slots.Go(func() {
			defer cancel()
			w.serve(slotCtx, cancel, next.repo, jit)
		})
		return
	}
}

// serve runs one just-in-time runner. A runner that has no job after a few
// minutes is stopped, since its job went elsewhere or was cancelled.
func (w *Watcher) serve(ctx context.Context, cancel context.CancelFunc, repo string, jit github.JIT) {
	idle := time.AfterFunc(w.idle, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.state.Slot != nil && w.state.Slot.Job == "" {
			cancel()
		}
	})
	defer idle.Stop()
	w.say("%s: fallback runner started.", repo)
	err := w.run.RunJIT(ctx, repo, jit.Config, func(job string) {
		w.update(func(st *State) {
			if st.Slot != nil {
				st.Slot.Job = job
			}
		})
	})

	w.mu.Lock()
	tookJob := w.state.Slot != nil && w.state.Slot.Job != ""
	w.mu.Unlock()
	switch {
	case err != nil && (tookJob || ctx.Err() == nil):
		w.say("%s: the fallback runner ended: %v.", repo, err)
	case !tookJob:
		w.say("%s: the fallback runner got no job and was stopped.", repo)
	}
	// GitHub removes a just-in-time runner after its job. One that got no
	// job, or was stopped during one, stays registered until removed here.
	removeCtx, done := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer done()
	if err := w.gh.RemoveRunner(removeCtx, repo, jit.RunnerID); err != nil {
		w.say("%s: the fallback runner could not be removed from GitHub: %v.", repo, err)
	}
	w.update(func(st *State) { st.Slot = nil })
	select {
	case w.freed <- struct{}{}:
	default:
	}
}
