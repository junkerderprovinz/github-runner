package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

func TestHistoryKeepsJobsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h, err := openHistory(path, fixed(t0))
	if err != nil {
		t.Fatal(err)
	}
	j, err := h.start("you/website", "build", t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.update(j.ID, func(j *Job) { j.Ended, j.Result = t0.Add(time.Minute), Passed }); err != nil {
		t.Fatal(err)
	}

	again, err := openHistory(path, fixed(t0.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	jobs := again.all()
	if len(jobs) != 1 || jobs[0].Name != "build" || jobs[0].Result != Passed {
		t.Fatalf("jobs = %+v", jobs)
	}
	if next, _ := again.start("you/website", "test", t0.Add(time.Hour)); next.ID == j.ID {
		t.Error("a new job reused an old id")
	}
}

func TestHistoryDropsJobsOlderThanTwoDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h, err := openHistory(path, fixed(t0))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{t0.Add(-50 * time.Hour), t0.Add(-47 * time.Hour), t0} {
		j, _ := h.start("you/website", "build", at)
		h.update(j.ID, func(j *Job) { j.Ended, j.Result = at.Add(time.Minute), Passed })
	}
	if got := len(h.all()); got != 2 {
		t.Errorf("%d jobs after adding, want 2", got)
	}

	later, err := openHistory(path, fixed(t0.Add(47*time.Hour+30*time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	if jobs := later.all(); len(jobs) != 1 || !jobs[0].Started.Equal(t0) {
		t.Errorf("jobs = %+v", jobs)
	}
}

func TestAJobLeftOpenByACrashIsClosedOnLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h, _ := openHistory(path, fixed(t0))
	h.start("you/website", "build", t0)

	again, err := openHistory(path, fixed(t0.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	j := again.all()[0]
	if j.Result != Cancelled || !j.Ended.Equal(t0) {
		t.Errorf("job = %+v", j)
	}
}

func TestExpectedDurationIsTheMedianOfEarlierPassedRuns(t *testing.T) {
	h, _ := openHistory(filepath.Join(t.TempDir(), "history.json"), fixed(t0))
	runs := []struct {
		name   string
		took   time.Duration
		result string
	}{
		{"build", 60 * time.Second, Passed},
		{"build", 90 * time.Second, Passed},
		{"build", 600 * time.Second, Failed},
		{"build", 120 * time.Second, Passed},
		{"test", 10 * time.Second, Passed},
	}
	at := t0
	for _, r := range runs {
		j, _ := h.start("you/website", r.name, at)
		h.update(j.ID, func(j *Job) { j.Ended, j.Result = at.Add(r.took), r.result })
		at = at.Add(time.Hour)
	}
	j, _ := h.start("you/website", "build", at)
	if j.Expected != 90_000 {
		t.Errorf("expected = %d ms, want 90000", j.Expected)
	}
	other, _ := h.start("you/backend", "build", at)
	if other.Expected != 0 {
		t.Errorf("another repository borrowed the estimate: %d", other.Expected)
	}
}

func TestHistoryUpdateReturnsTheUpdatedJobAfterPruning(t *testing.T) {
	for _, tc := range []struct {
		name    string
		expired int
		later   bool
	}{
		{"last_job", 1, false},
		{"last_job_multiple_expired", 2, false},
		{"followed_by_job", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := t0
			path := filepath.Join(t.TempDir(), "history.json")
			h, err := openHistory(path, func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			for range tc.expired {
				j, err := h.start("you/website", "old", now)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := h.update(j.ID, func(j *Job) { j.Ended, j.Result = now, Passed }); err != nil {
					t.Fatal(err)
				}
			}
			now = t0.Add(47 * time.Hour)
			current, err := h.start("you/website", "build", now)
			if err != nil {
				t.Fatal(err)
			}
			wantJobs := 1
			var later Job
			if tc.later {
				later, err = h.start("you/website", "test", now)
				if err != nil {
					t.Fatal(err)
				}
				wantJobs++
			}

			now = t0.Add(Keep + time.Hour)
			want := current
			want.Ended, want.Result = now, Passed
			got, err := h.update(current.ID, func(j *Job) { j.Ended, j.Result = now, Passed })
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("updated job = %+v, want %+v", got, want)
			}
			jobs := h.all()
			if len(jobs) != wantJobs || jobs[0] != want {
				t.Fatalf("jobs after pruning = %+v", jobs)
			}
			if tc.later && jobs[1] != later {
				t.Errorf("later job was changed: %+v", jobs[1])
			}
			again, err := openHistory(path, fixed(now))
			if err != nil {
				t.Fatal(err)
			}
			if saved := again.all(); len(saved) != wantJobs || saved[0] != want {
				t.Errorf("saved jobs = %+v", saved)
			}
		})
	}
}

func TestHistoryUpdateReturnsTheJobWhenItIsPruned(t *testing.T) {
	now := t0
	path := filepath.Join(t.TempDir(), "history.json")
	h, err := openHistory(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	j, err := h.start("you/website", "build", now)
	if err != nil {
		t.Fatal(err)
	}
	now = t0.Add(Keep + time.Hour)
	want := j
	want.Workflow = "CI"
	got, err := h.update(j.ID, func(j *Job) { j.Workflow = "CI" })
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("updated job = %+v, want %+v", got, want)
	}
	if jobs := h.all(); len(jobs) != 0 {
		t.Errorf("expired job was kept: %+v", jobs)
	}
	again, err := openHistory(path, fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	if jobs := again.all(); len(jobs) != 0 {
		t.Errorf("expired job was saved: %+v", jobs)
	}
}

func TestHistoryUpdateReturnsTheJobWhenSaveFails(t *testing.T) {
	now := t0
	path := filepath.Join(t.TempDir(), "history.json")
	h, err := openHistory(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.start("you/website", "old", now); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(47 * time.Hour)
	j, err := h.start("you/website", "build", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}

	now = t0.Add(Keep + time.Hour)
	want := j
	want.Ended, want.Result = now, Passed
	got, err := h.update(j.ID, func(j *Job) { j.Ended, j.Result = now, Passed })
	var renameErr *os.LinkError
	if !errors.As(err, &renameErr) || renameErr.Op != "rename" {
		t.Errorf("save error = %v, want rename error", err)
	}
	if got != want {
		t.Errorf("updated job = %+v, want %+v", got, want)
	}
	if jobs := h.all(); len(jobs) != 1 || jobs[0] != want {
		t.Errorf("jobs after failed save = %+v", jobs)
	}
}

func TestHistoryUpdateOfMissingJobDoesNothing(t *testing.T) {
	h, err := openHistory(filepath.Join(t.TempDir(), "history.json"), fixed(t0))
	if err != nil {
		t.Fatal(err)
	}
	j, err := h.start("you/website", "build", t0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.update(j.ID+1, func(*Job) { t.Fatal("updated a missing job") })
	if err != nil || got != (Job{}) {
		t.Errorf("missing job update = %+v, %v", got, err)
	}
	if jobs := h.all(); len(jobs) != 1 || jobs[0] != j {
		t.Errorf("history changed: %+v", jobs)
	}
}

func fixed(at time.Time) func() time.Time {
	return func() time.Time { return at }
}
