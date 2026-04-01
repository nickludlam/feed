---
name: rss-digest
description: "Agentic RSS manager using the feed CLI. Optimized for 'zero-backlog' subscription where only new posts are surfaced and read entries are automatically archived."
metadata: {"openclaw": {"emoji": "📡", "requires": {"bins": ["feed"]}, "install": [{"kind": "brew", "formula": "odysseus0/tap/feed", "bins": ["feed"], "label": "Install via Homebrew"}, {"kind": "go", "package": "github.com/odysseus0/feed/cmd/feed@latest", "bins": ["feed"], "label": "Install via Go"}]}}
---

# RSS Digest

Manage RSS subscriptions and extract high-signal updates using the `feed` CLI.

## Workflows

### 1. Subscribe to New Content (Zero-Backlog)
When a user provides a website or RSS URL:
1. **Add:** Run `feed add feed <url>`.
2. **Identify:** Run `feed get feeds` to find the new `feed_id`.
3. **Silence Backlog:** Immediately run `feed update feed <feed_id> --read`. 
   > **Note:** This ensures the user is only notified of *future* posts.

### 2. Fetch and Summarize
1. **Sync:** Run `feed fetch` to pull the latest updates.
2. **Triage:** Run `feed get entries --limit 25` to list unread items.
3. **Summarize:** For relevant entries, use `feed get entry <entry_id>`.

## Commands

| Command | Action |
| :--- | :--- |
| `feed add feed <url>` | Subscribe to a new RSS/Atom feed. |
| `feed update feed <id> --read` | Mark **all** current posts in a feed as read. |
| `feed update entries --read <id>` | Mark a specific entry as read. |
| `feed get feeds` | List all subscriptions and their IDs. |
| `feed fetch` | Refresh all feeds for new posts. |
| `feed fetch -f` | Bypass HTTP cache and force a full re-parsing of entries. |
| `feed get entries --limit N` | List recent unread entries. |
| `feed get entry <id>` | View the full text/markdown of a specific post. |

## Usage Guidelines

* **Initial Subscription:** Always mark all existing entries as read immediately after adding a new feed to prevent a "backlog flood."
* **Consumption Auto-Read:** If a user asks for the details or content of a specific entry (e.g., "Tell me more about [Post X]"), run `feed update entries --read <entry_id>` immediately after fetching it.
* **State Management:** Do not mark entries as read during a general "What's new?" list; only do so once the content is specifically requested or the user explicitly asks to archive it.
* **Efficiency:** Use the default table output for scanning; avoid JSON to save tokens.
* **Metadata Repair:** If entry metadata (like URLs) appears missing or broken, run `feed fetch -f` to bypass the cache and force a full re-parsing of the entries.