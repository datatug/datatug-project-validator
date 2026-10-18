package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/datatug/datatug-core/pkg/datatug"
	"github.com/datatug/datatug-core/pkg/storage"
	"github.com/datatug/datatug-core/pkg/storage/filestore"
)

var (
	osExit                    = os.Exit
	osStderr        io.Writer = os.Stderr
	osStdout        io.Writer = os.Stdout
	getArgs                   = func() []string { return os.Args }
	getProjectStore           = func(projPath string) datatug.ProjectStore {
		store, _ := filestore.NewSingleProjectStore(projPath, "")
		return store.GetProjectStore(storage.SingleProjectID)
	}
)

func main() {
	projPath := getArgs()[1]
	_, err := fmt.Fprintln(osStdout, "Project path:", projPath)
	if err != nil {
		_, _ = fmt.Fprintf(osStderr, "failed to print project path: %s\n", err)
		osExit(1)
		return
	}
	ctx := context.Background()
	projectStore := getProjectStore(projPath)
	var p *datatug.Project
	p, err = projectStore.LoadProject(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(osStderr, "failed to load project: %s\n", err)
		osExit(1)
		return
	}
	if err = p.Validate(); err != nil {
		_, _ = fmt.Fprintf(osStderr, "failed to validate project: %s\n", err)
		osExit(1)
		return
	}
	_, _ = fmt.Fprintln(osStderr, "DataTug project is valid")
}
