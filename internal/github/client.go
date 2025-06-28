package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v63/github"
)

type Client struct {
	client *github.Client
}

type IssueWithComments struct {
	Issue    *github.Issue
	Comments []*github.IssueComment
}

func NewClient(token, baseURL string) *Client {
	client := github.NewClient(nil).WithAuthToken(token)

	if baseURL != "" {
		clientWithBaseURL, err := client.WithEnterpriseURLs(baseURL, baseURL)
		if err == nil {
			client = clientWithBaseURL
		}
	}

	return &Client{
		client: client,
	}
}

func (c *Client) FetchIssue(ctx context.Context, owner, repo string, issueNumber int) (*IssueWithComments, error) {
	issue, _, err := c.client.Issues.Get(ctx, owner, repo, issueNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue #%d: %w", issueNumber, err)
	}

	comments, err := c.fetchIssueComments(ctx, owner, repo, issueNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch comments for issue #%d: %w", issueNumber, err)
	}

	return &IssueWithComments{
		Issue:    issue,
		Comments: comments,
	}, nil
}

func (c *Client) FetchAllIssues(ctx context.Context, owner, repo string) ([]*IssueWithComments, error) {
	opt := &github.IssueListByRepoOptions{
		State:       "all",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allIssues []*github.Issue
	for {
		issues, resp, err := c.client.Issues.ListByRepo(ctx, owner, repo, opt)
		if err != nil {
			return nil, fmt.Errorf("failed to list issues: %w", err)
		}
		allIssues = append(allIssues, issues...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	issuesWithComments := make([]*IssueWithComments, 0, len(allIssues))
	for _, issue := range allIssues {
		if issue.PullRequestLinks != nil {
			continue
		}

		comments, err := c.fetchIssueComments(ctx, owner, repo, issue.GetNumber())
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments for issue #%d: %w", issue.GetNumber(), err)
		}

		issuesWithComments = append(issuesWithComments, &IssueWithComments{
			Issue:    issue,
			Comments: comments,
		})
	}

	return issuesWithComments, nil
}

func (c *Client) FetchIssuesByLabels(ctx context.Context, owner, repo string, labels []string) ([]*IssueWithComments, error) {
	opt := &github.IssueListByRepoOptions{
		State:       "all",
		Labels:      labels,
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allIssues []*github.Issue
	for {
		issues, resp, err := c.client.Issues.ListByRepo(ctx, owner, repo, opt)
		if err != nil {
			return nil, fmt.Errorf("failed to list issues by labels %v: %w", labels, err)
		}
		allIssues = append(allIssues, issues...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	issuesWithComments := make([]*IssueWithComments, 0, len(allIssues))
	for _, issue := range allIssues {
		if issue.PullRequestLinks != nil {
			continue
		}

		comments, err := c.fetchIssueComments(ctx, owner, repo, issue.GetNumber())
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments for issue #%d: %w", issue.GetNumber(), err)
		}

		issuesWithComments = append(issuesWithComments, &IssueWithComments{
			Issue:    issue,
			Comments: comments,
		})
	}

	return issuesWithComments, nil
}

func (c *Client) fetchIssueComments(ctx context.Context, owner, repo string, issueNumber int) ([]*github.IssueComment, error) {
	opt := &github.IssueListCommentsOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allComments []*github.IssueComment
	for {
		comments, resp, err := c.client.Issues.ListComments(ctx, owner, repo, issueNumber, opt)
		if err != nil {
			return nil, err
		}
		allComments = append(allComments, comments...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return allComments, nil
}
