//go:build localtests

package gitlet

import (
	"testing"
)

func TestNewGitInfo(t *testing.T) {
	// create .git folder and test config
	_, err := RunCommand(".", "git", "init")
	if err != nil {
		t.Error(err)
		return
	}

	_, err = RunCommand(".", "git", "config", "user.name", "Michael")
	if err != nil {
		t.Error(err)
		return
	}

	_, err = RunCommand(".", "git", "config", "user.email", "a@dbc.de")
	if err != nil {
		t.Error(err)
		return
	}

	t.Cleanup(func() {
		_, err = RunCommand(".", "rm", "-rf", ".git")
		if err != nil {
			t.Error(err)
		}
	})

	type args struct {
		msg string
	}
	tests := []struct {
		name        string
		args        args
		wantGitInfo *Message
		wantErr     bool
	}{
		{name: "test1", args: args{"test"},
			wantGitInfo: &Message{
				Msg: "test",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotGitInfo, err := NewGitInfo(tt.args.msg, LocalScope)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewGitInfo() error = %v, wantErr %v", err, tt.wantErr)
				if err != nil {
					t.Logf("NewGitInfo() error = %v", err)
				}
				return
			}

			if gotGitInfo.Msg != tt.wantGitInfo.Msg {
				t.Errorf("NewGitInfo() gotGitInfo.Msg = %v, want %v", gotGitInfo.Msg, tt.wantGitInfo.Msg)
			}

		})
	}
}

func TestGetDiff(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"test 1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GetDiff()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetDiff() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}
