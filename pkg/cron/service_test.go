package cron

import (
	"path/filepath"
	"testing"
)

func TestCheckJobsDoesNotResurrectExternallyRemovedJob(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "jobs.json")

	csGateway := NewCronService(storePath, nil)
	every := int64(60000)
	job, err := csGateway.AddJob(
		"news",
		CronSchedule{Kind: "every", EveryMS: &every},
		"msg",
		false,
		"",
		"",
	)
	if err != nil {
		t.Fatalf("add job: %v", err)
	}

	csCLI := NewCronService(storePath, nil)
	if removed := csCLI.RemoveJob(job.ID); !removed {
		t.Fatalf("expected remove job %s", job.ID)
	}

	csGateway.running = true
	csGateway.checkJobs()

	csVerify := NewCronService(storePath, nil)
	if got := len(csVerify.ListJobs(true)); got != 0 {
		t.Fatalf("expected no jobs after external remove, got %d", got)
	}
}

func TestCheckJobsPicksUpExternallyAddedJob(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "jobs.json")

	csGateway := NewCronService(storePath, nil)

	csCLI := NewCronService(storePath, nil)
	every := int64(60000)
	job, err := csCLI.AddJob(
		"news",
		CronSchedule{Kind: "every", EveryMS: &every},
		"msg",
		false,
		"",
		"",
	)
	if err != nil {
		t.Fatalf("add job: %v", err)
	}

	csGateway.running = true
	csGateway.checkJobs()

	jobs := csGateway.ListJobs(true)
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job after external add, got %d", len(jobs))
	}
	if jobs[0].ID != job.ID {
		t.Fatalf("expected job id %s, got %s", job.ID, jobs[0].ID)
	}
}
