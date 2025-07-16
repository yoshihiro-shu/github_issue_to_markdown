# GitHub Issue to Markdown

GitHubのIssueを取得してMarkdownファイルに変換するコマンドラインツールです。各Issueは、すべてのコメントを含む個別のMarkdownファイルとして保存されます。

## 機能

- GitHubリポジトリから単一または全てのIssueを取得
- Issueとコメントを整形されたMarkdownに変換
- GitHub Enterprise Server (GHES) をサポート
- メタデータ（ステータス、作成者、ラベル、日付）を含む構造化された出力
- クリーンなファイル名生成: `{repo}_issue_{number}.md`
- 単一ファイル出力オプション：全Issueを目次付きの1つのファイルに保存

## インストール

### ソースからインストール

```bash
go install git.pepabo.com/yoshio/github_issue_to_markdown/cmd/github-issue-to-markdown@latest
```

### ローカルでビルド

```bash
git clone https://git.pepabo.com/yoshio/github_issue_to_markdown.git
cd github_issue_to_markdown
go build -o github-issue-to-markdown ./cmd/github-issue-to-markdown/
```

## 使い方

### 前提条件

適切な権限を持つGitHub Personal Access Tokenが必要です：
- パブリックリポジトリの場合: `public_repo` スコープ
- プライベートリポジトリの場合: `repo` スコープ

トークンを環境変数として設定します：
```bash
export GITHUB_TOKEN="your-token-here"
```

### 基本的な使い方

リポジトリから全てのIssueを取得：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World
```

特定のIssueを取得：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --issue 1
```

ラベルでIssueを絞り込み：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --labels bug,enhancement
```

全Issueを1つのファイルに保存：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --single-file
```

絞り込んだIssueを1つのファイルに保存：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --labels bug --single-file
```

出力ディレクトリを指定：
```bash
github-issue-to-markdown --owner octocat --repo Hello-World --output ./issues
```

### GitHub Enterprise Server

GHESの場合、ベースURLを設定します：
```bash
export GITHUB_BASE_URL="https://github.your-company.com"
github-issue-to-markdown --owner your-org --repo your-repo
```

またはフラグで指定：
```bash
github-issue-to-markdown --owner your-org --repo your-repo --base-url https://github.your-company.com
```

### コマンドラインオプション

```
使い方:
  github-issue-to-markdown [flags]

フラグ:
      --base-url string   GitHub Enterprise ベースURL (オプション)
  -h, --help              ヘルプを表示
  -i, --issue string      取得する特定のIssue番号 (指定しない場合は全て取得)
  -l, --labels strings    ラベルでIssueを絞り込み (カンマ区切り)
  -d, --output string     Markdownファイルの出力ディレクトリ (デフォルト ".")
  -o, --owner string      GitHubリポジトリのオーナー (必須)
  -r, --repo string       GitHubリポジトリ名 (必須)
  -s, --single-file       個別ファイルでなく単一ファイルに全Issueを出力
  -t, --token string      GitHub personal access token (GITHUB_TOKEN環境変数も使用可)
```

## 出力フォーマット

各Issueは以下の構造でMarkdownファイルとして保存されます：

```markdown
# Issue #1: Issue タイトル

## Metadata

**Status**: open/closed
**Author**: username
**Created**: 2024-01-01
**Updated**: 2024-01-02
**Labels**: bug, enhancement

## Description

Issueの本文...

## Comments

### Comment by username on 2024-01-03 12:34:56

コメント内容...

---

### Comment by another-user on 2024-01-04 15:00:00

別のコメント...

---
```

## 開発

### 必要条件

- Go 1.24.0 以降
- テスト用のGitHub Personal Access Token

### プロジェクト構造

```
.
├── cmd/
│   └── github-issue-to-markdown/   # CLIアプリケーション
├── internal/
│   ├── github/                     # GitHub APIクライアント
│   └── converter/                  # Markdownコンバーター
└── go.mod
```

### テスト

全てのテストを実行：
```bash
go test ./...
```

GitHub APIを使用したテストを実行（トークンが必要）：
```bash
export GITHUB_TOKEN="your-token"
export TEST_GITHUB_OWNER="octocat"
export TEST_GITHUB_REPO="Hello-World"
go test ./... -v
```

### ビルド

```bash
go build -o github-issue-to-markdown ./cmd/github-issue-to-markdown/
```

## 依存関係

- [github.com/google/go-github/v63](https://github.com/google/go-github) - GitHub APIクライアントライブラリ
- [github.com/spf13/cobra](https://github.com/spf13/cobra) - CLIフレームワーク

## ライセンス

このプロジェクトはMITライセンスの下でライセンスされています。詳細は[LICENSE](LICENSE)ファイルを参照してください。

## コントリビューション

[コントリビューションガイドラインは今後追加予定]

## 作者

Yoshihiro Shu