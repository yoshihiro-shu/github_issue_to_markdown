# GitHub Issue to Markdown

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A command-line tool that fetches GitHub issues and converts them to Markdown files. Each issue is saved as a separate markdown file with all comments included.

[日本語版 README](README.ja.md)

## Features

- Fetch single or all issues from a GitHub repository
- Convert issues and their comments to well-formatted Markdown
- Support for GitHub Enterprise Server (GHES)
- Structured output with metadata (status, author, labels, dates)
- Clean filename generation: `{repo}_issue_{number}.md`
- Single file output option: Save all issues to one file with table of contents

## Installation

### From source

```bash
go install git.pepabo.com/yoshio/github_issue_to_markdown/cmd/github-issue-to-markdown@latest
```

### Build locally

```bash
git clone https://git.pepabo.com/yoshio/github_issue_to_markdown.git
cd github_issue_to_markdown
go build -o github-issue-to-markdown ./cmd/github-issue-to-markdown/
```

## Usage

### Prerequisites

You need a GitHub Personal Access Token with appropriate permissions:
- For public repositories: `public_repo` scope
- For private repositories: `repo` scope

Set your token as an environment variable:
```bash
export GITHUB_TOKEN="your-token-here"
```

### Basic usage

Fetch all issues from a repository:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World
```

Fetch a specific issue:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --issue 1
```

Fetch issues by labels:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --labels bug,enhancement
```

Save all issues to a single file:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --single-file
```

Save filtered issues to a single file:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --labels bug --single-file
```

Specify output directory:
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --output ./issues
```

### GitHub Enterprise Server

For GHES installations, set the base URL:
```bash
export GITHUB_BASE_URL="https://github.your-company.com"
github-issue-to-markdown --owner your-org --repo your-repo
```

Or use the flag:
```bash
github-issue-to-markdown --owner your-org --repo your-repo --base-url https://github.your-company.com
```

### Command-line options

```
Usage:
  github-issue-to-markdown [flags]

Flags:
      --base-url string   GitHub Enterprise base URL (optional)
  -h, --help              help for github-issue-to-markdown
  -i, --issue string      Specific issue number to fetch (optional, fetches all if not specified)
  -l, --labels strings    Filter issues by labels (comma-separated)
  -d, --output string     Output directory for markdown files (default ".")
  -o, --owner string      GitHub repository owner (required)
  -r, --repo string       GitHub repository name (required)
  -s, --single-file       Output all issues to a single file instead of separate files
  -t, --token string      GitHub personal access token (can also use GITHUB_TOKEN env var)
```

## Output format

### Separate files (default)

Each issue is saved as a Markdown file with the following structure:

```markdown
# Issue #1: Issue Title

## Metadata

**Status**: open/closed
**Author**: username
**Created**: 2024-01-01
**Updated**: 2024-01-02
**Labels**: bug, enhancement

## Description

Issue body content...

## Comments

### Comment by username on 2024-01-03 12:34:56

Comment content...

---

### Comment by another-user on 2024-01-04 15:00:00

Another comment...

---
```

### Single file (with --single-file option)

All issues are saved to a single file (`{repo}_all_issues.md`) with the following structure:

```markdown
# Repository Issues

## Table of Contents

- [Issue #1: First Issue](#issue-1-first-issue)
- [Issue #2: Second Issue](#issue-2-second-issue)
- [Issue #3: Third Issue](#issue-3-third-issue)

---

# Issue #1: First Issue

## Metadata
...

## Description
...

## Comments
...

---

# Issue #2: Second Issue

## Metadata
...
```

## Development

### Requirements

- Go 1.24.0 or later
- GitHub Personal Access Token for testing

### Project structure

```
.
├── cmd/
│   └── github-issue-to-markdown/   # CLI application
├── internal/
│   ├── github/                     # GitHub API client
│   └── converter/                  # Markdown converter
└── go.mod
```

### Testing

Run all tests:
```bash
go test ./...
```

Run tests with GitHub API (requires token):
```bash
export GITHUB_TOKEN="your-token"
export TEST_GITHUB_OWNER="octocat"
export TEST_GITHUB_REPO="Hello-World"
go test ./... -v
```

### Building

```bash
go build -o github-issue-to-markdown ./cmd/github-issue-to-markdown/
```

## Dependencies

- [github.com/google/go-github/v63](https://github.com/google/go-github) - GitHub API client library
- [github.com/spf13/cobra](https://github.com/spf13/cobra) - CLI framework

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contributing

[Contributing guidelines to be added]

## Author

Yoshihiro Shu