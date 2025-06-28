package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"
	"git.pepabo.com/yoshio/github_issue_to_markdown/internal/converter"
	"git.pepabo.com/yoshio/github_issue_to_markdown/internal/github"
)

var (
	owner       string
	repo        string
	issueNumber string
	labels      []string
	outputDir   string
	token       string
	baseURL     string
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "github-issue-to-markdown",
		Short: "Convert GitHub issues to markdown files",
		Long: `A tool that fetches GitHub issues and converts them to markdown files.
Each issue is saved as a separate markdown file with all comments included.`,
		RunE: runCommand,
	}

	cmd.Flags().StringVarP(&owner, "owner", "o", "", "GitHub repository owner (required)")
	cmd.Flags().StringVarP(&repo, "repo", "r", "", "GitHub repository name (required)")
	cmd.Flags().StringVarP(&issueNumber, "issue", "i", "", "Specific issue number to fetch (optional, fetches all if not specified)")
	cmd.Flags().StringSliceVarP(&labels, "labels", "l", []string{}, "Filter issues by labels (comma-separated)")
	cmd.Flags().StringVarP(&outputDir, "output", "d", ".", "Output directory for markdown files")
	cmd.Flags().StringVarP(&token, "token", "t", os.Getenv("GITHUB_TOKEN"), "GitHub personal access token (can also use GITHUB_TOKEN env var)")
	cmd.Flags().StringVar(&baseURL, "base-url", os.Getenv("GITHUB_BASE_URL"), "GitHub Enterprise base URL (optional)")

	cmd.MarkFlagRequired("owner")
	cmd.MarkFlagRequired("repo")

	return cmd
}

func runCommand(cmd *cobra.Command, args []string) error {
	if token == "" {
		return fmt.Errorf("GitHub token is required (use --token or GITHUB_TOKEN environment variable)")
	}

	if issueNumber != "" && len(labels) > 0 {
		return fmt.Errorf("cannot specify both --issue and --labels options")
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	client := github.NewClient(token, baseURL)
	conv := converter.New()
	ctx := context.Background()

	if issueNumber != "" {
		num, err := strconv.Atoi(issueNumber)
		if err != nil {
			return fmt.Errorf("invalid issue number: %w", err)
		}

		slog.Info("Fetching single issue", "owner", owner, "repo", repo, "issue", num)
		issue, err := client.FetchIssue(ctx, owner, repo, num)
		if err != nil {
			return fmt.Errorf("failed to fetch issue: %w", err)
		}

		if err := saveIssue(conv, outputDir, repo, issue); err != nil {
			return err
		}

		slog.Info("Successfully saved issue", "issue", num)
	} else if len(labels) > 0 {
		slog.Info("Fetching issues by labels", "owner", owner, "repo", repo, "labels", labels)
		issues, err := client.FetchIssuesByLabels(ctx, owner, repo, labels)
		if err != nil {
			return fmt.Errorf("failed to fetch issues by labels: %w", err)
		}

		slog.Info("Found issues", "count", len(issues), "labels", labels)
		for _, issue := range issues {
			if err := saveIssue(conv, outputDir, repo, issue); err != nil {
				return err
			}
		}

		slog.Info("Successfully saved issues by labels", "count", len(issues), "labels", labels)
	} else {
		slog.Info("Fetching all issues", "owner", owner, "repo", repo)
		issues, err := client.FetchAllIssues(ctx, owner, repo)
		if err != nil {
			return fmt.Errorf("failed to fetch issues: %w", err)
		}

		slog.Info("Found issues", "count", len(issues))
		for _, issue := range issues {
			if err := saveIssue(conv, outputDir, repo, issue); err != nil {
				return err
			}
		}

		slog.Info("Successfully saved all issues", "count", len(issues))
	}

	return nil
}

func saveIssue(conv *converter.Converter, outputDir, repo string, issue *github.IssueWithComments) error {
	markdown := conv.ConvertToMarkdown(issue)
	filename := conv.GenerateFilename(repo, issue.Issue)
	filepath := filepath.Join(outputDir, filename)

	if err := os.WriteFile(filepath, []byte(markdown), 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", filename, err)
	}

	slog.Info("Saved issue", "file", filename, "issue", issue.Issue.GetNumber())
	return nil
}