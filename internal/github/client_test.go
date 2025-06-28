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
