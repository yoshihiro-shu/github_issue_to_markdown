package main

import (
	"os"
	"testing"
)

func TestCommand(t *testing.T) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		t.Skip("GITHUB_TOKEN not set")
	}

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "missing required flags",
			args:    []string{},
			wantErr: true,
		},
		{
			name: "valid arguments",
			args: []string{
				"--owner", "octocat",
				"--repo", "Hello-World",
				"--output", t.TempDir(),
			},
			wantErr: false,
		},
		{
			name: "single issue",
			args: []string{
				"--owner", "octocat",
				"--repo", "Hello-World",
				"--issue", "1",
				"--output", t.TempDir(),
			},
			wantErr: false,
		},
		{
			name: "single file output",
			args: []string{
				"--owner", "octocat",
				"--repo", "Hello-World",
				"--single-file",
				"--output", t.TempDir(),
			},
			wantErr: false,
		},
		{
			name: "single file with labels",
			args: []string{
				"--owner", "octocat",
				"--repo", "Hello-World",
				"--labels", "bug",
				"--single-file",
				"--output", t.TempDir(),
			},
			wantErr: false,
		},
		{
			name: "invalid: issue and single-file",
			args: []string{
				"--owner", "octocat",
				"--repo", "Hello-World",
				"--issue", "1",
				"--single-file",
				"--output", t.TempDir(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRootCommand()
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && len(tt.args) > 0 {
				for i, arg := range tt.args {
					if arg == "--output" && i+1 < len(tt.args) {
						outputDir := tt.args[i+1]
						files, err := os.ReadDir(outputDir)
						if err != nil {
							t.Errorf("Failed to read output directory: %v", err)
						}
						if len(files) == 0 {
							t.Error("No files were created in output directory")
						}
						for _, file := range files {
							t.Logf("Created file: %s", file.Name())
						}
					}
				}
			}
		})
	}
}