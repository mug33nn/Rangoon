package server

import (
	"testing"
	"time"

	"rangoon/internal/protocol"
)

func TestExpireQueuedTasks(t *testing.T) {
	sess := &Session{}
	now := time.Now()
	sess.Tasks = []protocol.Task{
		{ID: "t1", Cmd: "pwd"},
		{ID: "t2", Cmd: "info"},
	}
	sess.TaskLog = []*TaskInfo{
		{ID: "t1", Cmd: "pwd", State: "queued", QueuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(-time.Second)},
		{ID: "t2", Cmd: "info", State: "queued", QueuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)},
	}

	expireQueuedTasks(sess, now)

	if len(sess.Tasks) != 1 || sess.Tasks[0].ID != "t2" {
		t.Fatalf("expired task was not removed from queue: %#v", sess.Tasks)
	}
	if sess.TaskLog[0].State != "expired" {
		t.Fatalf("expired task state = %q, want expired", sess.TaskLog[0].State)
	}
	if sess.TaskLog[0].DoneAt.IsZero() {
		t.Fatal("expired task DoneAt was not set")
	}
	if sess.TaskLog[1].State != "queued" {
		t.Fatalf("unexpired task state = %q, want queued", sess.TaskLog[1].State)
	}
}

func TestCancelQueuedTask(t *testing.T) {
	srv := New("psk")
	sess := &Session{}
	id, err := srv.Enqueue(sess, "pwd", nil)
	if err != nil {
		t.Fatal(err)
	}

	if !srv.CancelQueuedTask(sess, id) {
		t.Fatal("queued task was not cancelled")
	}
	if len(sess.Tasks) != 0 {
		t.Fatalf("queued task still present: %#v", sess.Tasks)
	}
	if got := sess.TaskLog[0].State; got != "cancelled" {
		t.Fatalf("task state = %q, want cancelled", got)
	}
}

func TestCancelQueuedTaskRejectsSentTask(t *testing.T) {
	srv := New("psk")
	sess := &Session{
		Tasks: []protocol.Task{},
		TaskLog: []*TaskInfo{
			{ID: "t1", Cmd: "pwd", State: "running", QueuedAt: time.Now(), SentAt: time.Now()},
		},
	}

	if srv.CancelQueuedTask(sess, "t1") {
		t.Fatal("sent/running task should not be cancelled by server")
	}
}
