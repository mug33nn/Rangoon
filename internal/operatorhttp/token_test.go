package operatorhttp

import "testing"

func TestPasswordAuthRoundTrip(t *testing.T) {
	dir := t.TempDir()
	auth, err := SetPasswordAuth(dir, "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !auth.Verify("correct horse battery staple") {
		t.Fatal("password did not verify")
	}
	if auth.Verify("wrong password") {
		t.Fatal("wrong password verified")
	}
	loaded, err := LoadPasswordAuth(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded == nil || !loaded.Verify("correct horse battery staple") {
		t.Fatal("stored password hash did not verify")
	}
}
