package operatorstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"rangoon/internal/operatorapi"
)

func TestStorePersistsSessionTasksAndAudit(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	sess := operatorapi.Session{
		ID:       "abc123",
		LastSeen: time.Now(),
		Meta:     &operatorapi.Meta{Hostname: "lab"},
	}
	if err := st.UpsertSession(sess); err != nil {
		t.Fatal(err)
	}
	if err := st.SetNote(sess.ID, "training vm"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetTags(sess.ID, []string{"linux", "lab", "linux"}); err != nil {
		t.Fatal(err)
	}
	if err := st.MergeTask(operatorapi.Task{SessionID: sess.ID, ID: "t1", Cmd: "info", State: operatorapi.TaskQueued}); err != nil {
		t.Fatal(err)
	}
	st.Audit(operatorapi.AuditEvent{Type: "task_queued", SessionID: sess.ID, TaskID: "t1"})

	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := reopened.Session(sess.ID)
	if !ok {
		t.Fatal("session missing after reopen")
	}
	if got.Note != "training vm" {
		t.Fatalf("note = %q", got.Note)
	}
	if len(got.Tags) != 2 {
		t.Fatalf("tags = %#v", got.Tags)
	}
	if tasks := reopened.Tasks(sess.ID); len(tasks) != 1 || tasks[0].ID != "t1" {
		t.Fatalf("tasks = %#v", tasks)
	}
	exp, err := reopened.ExportSession(sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(exp.Audit) != 1 {
		t.Fatalf("audit events = %#v", exp.Audit)
	}
}

func TestStoreRemoveSessionDeletesRecordAndTasks(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	sess := operatorapi.Session{ID: "abc123", LastSeen: time.Now()}
	other := operatorapi.Session{ID: "def456", LastSeen: time.Now()}
	if err := st.UpsertSession(sess); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertSession(other); err != nil {
		t.Fatal(err)
	}
	if err := st.MergeTask(operatorapi.Task{SessionID: sess.ID, ID: "t1", Cmd: "info", State: operatorapi.TaskQueued}); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveSession(sess.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Session(sess.ID); ok {
		t.Fatal("session still exists after removal")
	}
	if tasks := st.Tasks(sess.ID); len(tasks) != 0 {
		t.Fatalf("tasks still exist after removal: %#v", tasks)
	}
	if _, ok := st.Session(other.ID); !ok {
		t.Fatal("unrelated session was removed")
	}
}

func TestStorePersistsListenerDefinitions(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	if err := st.SaveListener(operatorapi.Listener{
		Name:      "lab",
		Type:      "https-beacon",
		BindAddr:  "0.0.0.0:8443",
		PublicURL: "https://192.168.0.205:8443",
		Status:    "running",
		Error:     "ignored",
		StartedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	listeners := reopened.Listeners()
	if len(listeners) != 1 {
		t.Fatalf("listeners = %#v", listeners)
	}
	if listeners[0].Name != "lab" || listeners[0].Status != "" || !listeners[0].StartedAt.IsZero() {
		t.Fatalf("listener was not saved as a clean definition: %#v", listeners[0])
	}

	if err := reopened.RemoveListener("lab"); err != nil {
		t.Fatal(err)
	}
	if listeners := reopened.Listeners(); len(listeners) != 0 {
		t.Fatalf("listener still exists after removal: %#v", listeners)
	}
}

func TestStoreWritesStructuredLogFiles(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	sess := operatorapi.Session{ID: "abc123", LastSeen: time.Now(), Meta: &operatorapi.Meta{Hostname: "lab"}}
	task := operatorapi.Task{SessionID: sess.ID, ID: "t1", Cmd: "info", State: operatorapi.TaskCompleted}
	result := operatorapi.ResultEvent{SessionID: sess.ID, TaskID: task.ID, Data: "ok", At: time.Now()}

	st.LogSession(sess, "session_seen")
	st.LogTask(task, "task_result")
	st.LogResult(result)
	st.LogOperatorCommand(operatorapi.OperatorCommandEvent{
		SessionID: sess.ID,
		Operator:  "ui-test",
		Line:      "help macos",
		LineType:  "command",
		Source:    "rangoon-ui",
	})

	gotResults := st.Results(sess.ID)
	if len(gotResults) != 1 {
		t.Fatalf("results = %#v", gotResults)
	}
	if gotResults[0].TaskID != task.ID || gotResults[0].Data != "ok" {
		t.Fatalf("result mismatch = %#v", gotResults[0])
	}
	gotTerminal := st.TerminalLog(sess.ID)
	if len(gotTerminal) != 1 {
		t.Fatalf("terminal log = %#v", gotTerminal)
	}
	if gotTerminal[0].Line != "help macos" || gotTerminal[0].LineType != "command" {
		t.Fatalf("terminal log mismatch = %#v", gotTerminal[0])
	}

	for _, name := range []string{"sessions.jsonl", "tasks.jsonl", "results.jsonl", "operator_terminal.jsonl"} {
		path := filepath.Join(dir, "logs", name)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(b) == 0 {
			t.Fatalf("%s is empty", name)
		}
	}
}
