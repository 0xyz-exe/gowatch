package main

import (
	"context"
	"net/netip"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestQueuePreventsDuplicateMonitorJobs(t *testing.T) {
	a := &App{jobs: make(chan int64, 1)}
	if !a.enqueue(5) {
		t.Fatal("first enqueue failed")
	}
	if a.enqueue(5) {
		t.Fatal("duplicate monitor enqueued")
	}
	if got := <-a.jobs; got != 5 {
		t.Fatalf("job id=%d", got)
	}
	a.active.Delete(int64(5)) // queued job completion normally releases this in run.
	if !a.enqueue(5) {
		t.Fatal("monitor could not be queued after completion")
	}
}

func TestEnqueueQueueSaturationReleasesMonitorLock(t *testing.T) {
	a := &App{jobs: make(chan int64, 1)}
	a.jobs <- 99
	if a.enqueue(1) {
		t.Fatal("enqueue should fail for a full queue")
	}
	<-a.jobs // free the bounded queue slot
	if !a.enqueue(1) {
		t.Fatal("failed queue attempt left monitor permanently active")
	}
}

func TestSchedulerEnqueuesPendingEnabledMonitor(t *testing.T) {
	a := monitorTestApp(t)
	a.jobs = make(chan int64, 2)
	a.ctx, a.cancel = context.WithCancel(context.Background())
	defer a.cancel()
	done := make(chan struct{})
	go func() { a.scheduler(); close(done) }()
	select {
	case id := <-a.jobs:
		if id != 1 {
			t.Fatalf("scheduler enqueued monitor %d, want 1", id)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("scheduler did not enqueue due monitor")
	}
	a.cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after cancellation")
	}
}

func TestNetworkPolicyCIDROptIn(t *testing.T) {
	t.Setenv("GOWATCH_ALLOWED_CIDRS", "192.168.1.0/24,fd00::/8")
	a := &App{}
	if _, err := a.authorizeIPs([]netip.Addr{netip.MustParseAddr("192.168.1.42")}); err != nil {
		t.Fatalf("allowed CIDR denied: %v", err)
	}
	if _, err := a.authorizeIPs([]netip.Addr{netip.MustParseAddr("169.254.169.254")}); err == nil {
		t.Fatal("metadata IP unexpectedly allowed")
	}
}

func TestWorkerPoolExitsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{jobs: make(chan int64), ctx: ctx, cancel: cancel}
	a.workers(2)
	cancel()
	done := make(chan struct{})
	go func() { a.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("workers did not stop after cancellation")
	}
}
