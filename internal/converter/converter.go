package converter

import (
	"fmt"
	"strings"

	"github.com/google/go-github/v63/github"
	localGithub "git.pepabo.com/yoshio/github_issue_to_markdown/internal/github"
)

type Converter struct{}

func New() *Converter {
	return &Converter{}
}

func (c *Converter) ConvertToMarkdown(issue *localGithub.IssueWithComments) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Issue #%d: %s\n\n", issue.Issue.GetNumber(), issue.Issue.GetTitle()))

	sb.WriteString("## Metadata\n\n")
	sb.WriteString(fmt.Sprintf("**Status**: %s\n", issue.Issue.GetState()))
	sb.WriteString(fmt.Sprintf("**Author**: %s\n", issue.Issue.GetUser().GetLogin()))
	sb.WriteString(fmt.Sprintf("**Created**: %s\n", issue.Issue.GetCreatedAt().Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("**Updated**: %s\n", issue.Issue.GetUpdatedAt().Format("2006-01-02")))

	if len(issue.Issue.Labels) > 0 {
		labels := make([]string, len(issue.Issue.Labels))
		for i, label := range issue.Issue.Labels {
			labels[i] = label.GetName()
		}
		sb.WriteString(fmt.Sprintf("**Labels**: %s\n", strings.Join(labels, ", ")))
	}

	sb.WriteString("\n## Description\n\n")
	if issue.Issue.Body != nil && *issue.Issue.Body != "" {
		sb.WriteString(*issue.Issue.Body)
		sb.WriteString("\n")
	}

	if len(issue.Comments) > 0 {
		sb.WriteString("\n## Comments\n\n")
		for _, comment := range issue.Comments {
			sb.WriteString(fmt.Sprintf("### Comment by %s on %s\n\n",
				comment.GetUser().GetLogin(),
				comment.GetCreatedAt().Format("2006-01-02 15:04:05")))
			sb.WriteString(comment.GetBody())
			sb.WriteString("\n\n---\n\n")
		}
	}

	return sb.String()
}

func (c *Converter) GenerateFilename(repo string, issue *github.Issue) string {
	return fmt.Sprintf("%s_issue_%d.md", repo, issue.GetNumber())
}

func (c *Converter) ConvertIssuesToSingleFile(repo string, issues []*localGithub.IssueWithComments) string {
	var sb strings.Builder

	// Title
	sb.WriteString(fmt.Sprintf("# %s Issues\n\n", repo))

	// Handle empty issues
	if len(issues) == 0 {
		sb.WriteString("No issues found.\n")
		return sb.String()
	}

	// Table of Contents
	sb.WriteString("## Table of Contents\n\n")
	for _, issue := range issues {
		anchor := fmt.Sprintf("issue-%d-%s", issue.Issue.GetNumber(), slugify(issue.Issue.GetTitle()))
		sb.WriteString(fmt.Sprintf("- [Issue #%d: %s](#%s)\n", 
			issue.Issue.GetNumber(), 
			issue.Issue.GetTitle(),
			anchor))
	}
	sb.WriteString("\n---\n\n")

	// Each issue
	for i, issue := range issues {
		if i > 0 {
			sb.WriteString("\n---\n\n")
		}
		sb.WriteString(c.ConvertToMarkdown(issue))
	}

	return sb.String()
}

func (c *Converter) GenerateSingleFilename(repo string) string {
	return fmt.Sprintf("%s_all_issues.md", repo)
}

// slugify creates a URL-friendly slug from a title
func slugify(title string) string {
	// Convert to lowercase and replace spaces with hyphens
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	
	// Remove special characters
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}
	
	return result.String()
}