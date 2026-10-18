package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/datatug/datatug-core/pkg/datatug"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

type mockProjectStore struct {
	datatug.ProjectStore
	loadProject func(ctx context.Context, o ...datatug.StoreOption) (*datatug.Project, error)
}

func (m mockProjectStore) LoadProject(ctx context.Context, o ...datatug.StoreOption) (*datatug.Project, error) {
	return m.loadProject(ctx, o...)
}

func TestMain_DefaultClosures(t *testing.T) {
	args := getArgs()
	if len(args) == 0 {
		t.Fatal("expected non-empty args")
	}
	ps := getProjectStore(t.TempDir())
	if ps == nil {
		t.Fatal("expected non-nil ProjectStore")
	}
}

func TestMain_Execution(t *testing.T) {
	origExit := osExit
	origStderr := osStderr
	origStdout := osStdout
	origArgs := getArgs
	origGetStore := getProjectStore
	t.Cleanup(func() {
		osExit = origExit
		osStderr = origStderr
		osStdout = origStdout
		getArgs = origArgs
		getProjectStore = origGetStore
	})

	getArgs = func() []string { return []string{"datatug-project-validator", "/test/project"} }

	t.Run("fails_when_printing_project_path_fails", func(t *testing.T) {
		exitCode := -1
		osExit = func(code int) { exitCode = code }
		osStdout = errWriter{}
		var errBuf bytes.Buffer
		osStderr = &errBuf

		main()

		if exitCode != 1 {
			t.Fatalf("expected exit code 1, got %d", exitCode)
		}
		if !strings.Contains(errBuf.String(), "failed to print project path") {
			t.Errorf("unexpected stderr: %s", errBuf.String())
		}
	})

	t.Run("fails_when_loading_project_fails", func(t *testing.T) {
		exitCode := -1
		osExit = func(code int) { exitCode = code }
		var outBuf, errBuf bytes.Buffer
		osStdout = &outBuf
		osStderr = &errBuf
		getProjectStore = func(string) datatug.ProjectStore {
			return mockProjectStore{
				loadProject: func(context.Context, ...datatug.StoreOption) (*datatug.Project, error) {
					return nil, errors.New("load boom")
				},
			}
		}

		main()

		if exitCode != 1 {
			t.Fatalf("expected exit code 1, got %d", exitCode)
		}
		if !strings.Contains(errBuf.String(), "failed to load project: load boom") {
			t.Errorf("unexpected stderr: %s", errBuf.String())
		}
	})

	t.Run("fails_when_validating_project_fails", func(t *testing.T) {
		exitCode := -1
		osExit = func(code int) { exitCode = code }
		var outBuf, errBuf bytes.Buffer
		osStdout = &outBuf
		osStderr = &errBuf
		getProjectStore = func(string) datatug.ProjectStore {
			return mockProjectStore{
				loadProject: func(context.Context, ...datatug.StoreOption) (*datatug.Project, error) {
					// Empty Project fails validation (missing ID/Title/etc)
					return &datatug.Project{}, nil
				},
			}
		}

		main()

		if exitCode != 1 {
			t.Fatalf("expected exit code 1, got %d", exitCode)
		}
		if !strings.Contains(errBuf.String(), "failed to validate project") {
			t.Errorf("unexpected stderr: %s", errBuf.String())
		}
	})

	t.Run("succeeds_for_valid_project", func(t *testing.T) {
		exitCode := -1
		osExit = func(code int) { exitCode = code }
		var outBuf, errBuf bytes.Buffer
		osStdout = &outBuf
		osStderr = &errBuf

		validProject := &datatug.Project{
			ProjectItem: datatug.ProjectItem{
				ProjItemBrief: datatug.ProjItemBrief{
					ID:    "test_proj",
					Title: "Test Project",
				},
				Access: "private",
			},
		}

		getProjectStore = func(string) datatug.ProjectStore {
			return mockProjectStore{
				loadProject: func(context.Context, ...datatug.StoreOption) (*datatug.Project, error) {
					return validProject, nil
				},
			}
		}

		main()

		if exitCode != -1 {
			t.Fatalf("expected no exit call, got code %d (stderr: %s)", exitCode, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "DataTug project is valid") {
			t.Errorf("expected success message on stderr, got: %s", errBuf.String())
		}
	})
}
