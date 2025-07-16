package converter

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-github/v63/github"
	localGithub "git.pepabo.com/yoshio/github_issue_to_markdown/internal/github"
)

func TestConvertToMarkdown(t *testing.T) {
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)
	commentCreatedAt := time.Date(2024, 1, 3, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		issue    *localGithub.IssueWithComments
		contains []string
	}{
		{
			name: "issue with comments",
			issue: &localGithub.IssueWithComments{
				Issue: &github.Issue{
					Number:    github.Int(1),
					Title:     github.String("Test Issue"),
					Body:      github.String("This is a test issue body"),
					State:     github.String("open"),
					User:      &github.User{Login: github.String("testuser")},
					CreatedAt: &github.Timestamp{Time: createdAt},
					UpdatedAt: &github.Timestamp{Time: updatedAt},
					Labels: []*github.Label{
						{Name: github.String("bug")},
						{Name: github.String("enhancement")},
					},
				},
				Comments: []*github.IssueComment{
					{
						ID:        github.Int64(1),
						Body:      github.String("First comment"),
						User:      &github.User{Login: github.String("commenter1")},
						CreatedAt: &github.Timestamp{Time: commentCreatedAt},
					},
					{
						ID:        github.Int64(2),
						Body:      github.String("Second comment"),
						User:      &github.User{Login: github.String("commenter2")},
						CreatedAt: &github.Timestamp{Time: commentCreatedAt},
					},
				},
			},
			contains: []string{
				"# Issue #1: Test Issue",
				"**Status**: open",
				"**Author**: testuser",
				"**Created**: 2024-01-01",
				"**Updated**: 2024-01-02",
				"**Labels**: bug, enhancement",
				"This is a test issue body",
				"## Comments",
				"### Comment by commenter1",
				"First comment",
				"### Comment by commenter2",
				"Second comment",
			},
		},
		{
			name: "issue without comments",
			issue: &localGithub.IssueWithComments{
				Issue: &github.Issue{
					Number:    github.Int(2),
					Title:     github.String("Issue Without Comments"),
					Body:      github.String("No comments here"),
					State:     github.String("closed"),
					User:      &github.User{Login: github.String("anotheruser")},
					CreatedAt: &github.Timestamp{Time: createdAt},
					UpdatedAt: &github.Timestamp{Time: updatedAt},
				},
				Comments: []*github.IssueComment{},
			},
			contains: []string{
				"# Issue #2: Issue Without Comments",
				"**Status**: closed",
				"**Author**: anotheruser",
				"No comments here",
			},
		},
		{
			name: "issue with nil body",
			issue: &localGithub.IssueWithComments{
				Issue: &github.Issue{
					Number:    github.Int(3),
					Title:     github.String("No Body Issue"),
					Body:      nil,
					State:     github.String("open"),
					User:      &github.User{Login: github.String("user3")},
					CreatedAt: &github.Timestamp{Time: createdAt},
					UpdatedAt: &github.Timestamp{Time: updatedAt},
				},
				Comments: []*github.IssueComment{},
			},
			contains: []string{
				"# Issue #3: No Body Issue",
				"**Status**: open",
				"**Author**: user3",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converter := New()
			markdown := converter.ConvertToMarkdown(tt.issue)

			for _, expected := range tt.contains {
				if !strings.Contains(markdown, expected) {
					t.Errorf("Expected markdown to contain %q, but it didn't.\nFull markdown:\n%s", expected, markdown)
				}
			}
		})
	}
}

func TestGenerateFilename(t *testing.T) {
	tests := []struct {
		name     string
		repo     string
		issue    *github.Issue
		expected string
	}{
		{
			name: "normal issue",
			repo: "test-repo",
			issue: &github.Issue{
				Number: github.Int(123),
				Title:  github.String("This is a normal title"),
			},
			expected: "test-repo_issue_123.md",
		},
		{
			name: "different repo",
			repo: "another-repo",
			issue: &github.Issue{
				Number: github.Int(456),
				Title:  github.String("Title with / and \\ and : and * and ?"),
			},
			expected: "another-repo_issue_456.md",
		},
		{
			name: "large issue number",
			repo: "my-project",
			issue: &github.Issue{
				Number: github.Int(9999),
				Title:  github.String("This is a very very very very very very very very very very long title that should be truncated"),
			},
			expected: "my-project_issue_9999.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converter := New()
			filename := converter.GenerateFilename(tt.repo, tt.issue)

			if filename != tt.expected {
				t.Errorf("GenerateFilename() = %q, want %q", filename, tt.expected)
			}
		})
	}
}

func TestConvertIssuesToSingleFile(t *testing.T) {
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)
	commentCreatedAt := time.Date(2024, 1, 3, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		repo     string
		issues   []*localGithub.IssueWithComments
		contains []string
	}{
		{
			name: "multiple issues in single file",
			repo: "test-repo",
			issues: []*localGithub.IssueWithComments{
				{
					Issue: &github.Issue{
						Number:    github.Int(1),
						Title:     github.String("First Issue"),
						Body:      github.String("First issue body"),
						State:     github.String("open"),
						User:      &github.User{Login: github.String("user1")},
						CreatedAt: &github.Timestamp{Time: createdAt},
						UpdatedAt: &github.Timestamp{Time: updatedAt},
						Labels: []*github.Label{
							{Name: github.String("bug")},
						},
					},
					Comments: []*github.IssueComment{
						{
							ID:        github.Int64(1),
							Body:      github.String("Comment on first issue"),
							User:      &github.User{Login: github.String("commenter1")},
							CreatedAt: &github.Timestamp{Time: commentCreatedAt},
						},
					},
				},
				{
					Issue: &github.Issue{
						Number:    github.Int(2),
						Title:     github.String("Second Issue"),
						Body:      github.String("Second issue body"),
						State:     github.String("closed"),
						User:      &github.User{Login: github.String("user2")},
						CreatedAt: &github.Timestamp{Time: createdAt},
						UpdatedAt: &github.Timestamp{Time: updatedAt},
					},
					Comments: []*github.IssueComment{},
				},
			},
			contains: []string{
				"# test-repo Issues",
				"## Table of Contents",
				"- [Issue #1: First Issue](#issue-1-first-issue)",
				"- [Issue #2: Second Issue](#issue-2-second-issue)",
				"# Issue #1: First Issue",
				"**Status**: open",
				"**Author**: user1",
				"**Labels**: bug",
				"First issue body",
				"### Comment by commenter1",
				"Comment on first issue",
				"# Issue #2: Second Issue",
				"**Status**: closed",
				"**Author**: user2",
				"Second issue body",
			},
		},
		{
			name: "single issue",
			repo: "another-repo",
			issues: []*localGithub.IssueWithComments{
				{
					Issue: &github.Issue{
						Number:    github.Int(10),
						Title:     github.String("Only Issue"),
						Body:      github.String("Only issue body"),
						State:     github.String("open"),
						User:      &github.User{Login: github.String("solo")},
						CreatedAt: &github.Timestamp{Time: createdAt},
						UpdatedAt: &github.Timestamp{Time: updatedAt},
					},
					Comments: []*github.IssueComment{},
				},
			},
			contains: []string{
				"# another-repo Issues",
				"## Table of Contents",
				"- [Issue #10: Only Issue](#issue-10-only-issue)",
				"# Issue #10: Only Issue",
			},
		},
		{
			name:   "empty issues",
			repo:   "empty-repo",
			issues: []*localGithub.IssueWithComments{},
			contains: []string{
				"# empty-repo Issues",
				"No issues found.",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converter := New()
			markdown := converter.ConvertIssuesToSingleFile(tt.repo, tt.issues)

			for _, expected := range tt.contains {
				if !strings.Contains(markdown, expected) {
					t.Errorf("Expected markdown to contain %q, but it didn't.\nFull markdown:\n%s", expected, markdown)
				}
			}
		})
	}
}

func TestGenerateSingleFilename(t *testing.T) {
	tests := []struct {
		name     string
		repo     string
		expected string
	}{
		{
			name:     "normal repo name",
			repo:     "test-repo",
			expected: "test-repo_all_issues.md",
		},
		{
			name:     "repo with underscore",
			repo:     "my_project",
			expected: "my_project_all_issues.md",
		},
		{
			name:     "repo with dots",
			repo:     "github.com.example",
			expected: "github.com.example_all_issues.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converter := New()
			filename := converter.GenerateSingleFilename(tt.repo)

			if filename != tt.expected {
				t.Errorf("GenerateSingleFilename() = %q, want %q", filename, tt.expected)
			}
		})
	}
}