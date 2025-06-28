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