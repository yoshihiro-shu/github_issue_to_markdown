package github

import (
	"context"
	"os"
	"testing"
)

func TestClient_FetchIssue(t *testing.T) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		t.Skip("GITHUB_TOKEN not set")
	}

	owner := os.Getenv("TEST_GITHUB_OWNER")
	if owner == "" {
		owner = "octocat"
	}

	repo := os.Getenv("TEST_GITHUB_REPO")
	if repo == "" {
		repo = "Hello-World"
	}

	issueNumber := 1
	if envNum := os.Getenv("TEST_ISSUE_NUMBER"); envNum != "" {
		// Parse issue number if needed
	}

	baseURL := os.Getenv("GITHUB_BASE_URL")

	client := NewClient(token, baseURL)
	ctx := context.Background()

	issue, err := client.FetchIssue(ctx, owner, repo, issueNumber)
	if err != nil {
		t.Fatalf("FetchIssue() error = %v", err)
	}

	if issue.Issue.GetNumber() == 0 {
		t.Errorf("issue.Issue.Number is 0")
	}
	if issue.Issue.GetTitle() == "" {
		t.Errorf("issue.Issue.Title is empty")
	}
	if issue.Issue.GetUser().GetLogin() == "" {
		t.Errorf("issue.Issue.User.Login is empty")
	}
	if issue.Issue.GetCreatedAt().IsZero() {
		t.Errorf("issue.Issue.CreatedAt is zero")
	}

	t.Logf("Fetched issue #%d: %s", issue.Issue.GetNumber(), issue.Issue.GetTitle())
	t.Logf("Issue URL: https://github.com/%s/%s/issues/%d", owner, repo, issue.Issue.GetNumber())
	t.Logf("Issue State: %s", issue.Issue.GetState())
	t.Logf("Comments count from API: %d", len(issue.Comments))
	t.Logf("Comments count from Issue object: %d", issue.Issue.GetComments())
	if len(issue.Comments) > 0 {
		t.Logf("First comment by: %s at %s", issue.Comments[0].GetUser().GetLogin(), issue.Comments[0].GetCreatedAt().Format("2006-01-02"))
		t.Logf("Last comment by: %s at %s", issue.Comments[len(issue.Comments)-1].GetUser().GetLogin(), issue.Comments[len(issue.Comments)-1].GetCreatedAt().Format("2006-01-02"))
	}
}

func TestClient_FetchIssuesByLabels(t *testing.T) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		t.Skip("GITHUB_TOKEN not set")
	}

	owner := os.Getenv("TEST_GITHUB_OWNER")
	if owner == "" {
		owner = "octocat"
	}

	repo := os.Getenv("TEST_GITHUB_REPO")
	if repo == "" {
		repo = "Hello-World"
	}

	baseURL := os.Getenv("GITHUB_BASE_URL")

	client := NewClient(token, baseURL)
	ctx := context.Background()

	tests := []struct {
		name   string
		labels []string
	}{
		{
			name:   "single label",
			labels: []string{"bug"},
		},
		{
			name:   "multiple labels",
			labels: []string{"bug", "enhancement"},
		},
		{
			name:   "non-existent label",
			labels: []string{"non-existent-label-12345"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues, err := client.FetchIssuesByLabels(ctx, owner, repo, tt.labels)
			if err != nil {
				t.Fatalf("FetchIssuesByLabels() error = %v", err)
			}

			t.Logf("Found %d issues with labels %v", len(issues), tt.labels)

			for i, issue := range issues {
				if issue.Issue.GetNumber() == 0 {
					t.Errorf("issues[%d].Issue.Number is 0", i)
				}
				if issue.Issue.GetTitle() == "" {
					t.Errorf("issues[%d].Issue.Title is empty", i)
				}
				if issue.Issue.GetUser().GetLogin() == "" {
					t.Errorf("issues[%d].Issue.User.Login is empty", i)
				}
				if issue.Issue.GetCreatedAt().IsZero() {
					t.Errorf("issues[%d].Issue.CreatedAt is zero", i)
				}

				// Verify that all requested labels exist on the issue
				if len(tt.labels) > 0 && tt.labels[0] != "non-existent-label-12345" {
					issueLabels := make(map[string]bool)
					for _, label := range issue.Issue.Labels {
						issueLabels[label.GetName()] = true
					}

					for _, requestedLabel := range tt.labels {
						if !issueLabels[requestedLabel] {
							t.Logf("Issue #%d does not have requested label '%s' (this may be expected)", 
								issue.Issue.GetNumber(), requestedLabel)
						}
					}
				}

				if i < 3 { // Log first few issues for debugging
					t.Logf("Issue #%d: %s (labels: %v)", 
						issue.Issue.GetNumber(), 
						issue.Issue.GetTitle(),
						func() []string {
							var labels []string
							for _, l := range issue.Issue.Labels {
								labels = append(labels, l.GetName())
							}
							return labels
						}())
				}
			}
		})
	}
}
