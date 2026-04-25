# Gator

A CLI RSS feed aggregator built in Go. Gator lets you register users, add RSS feeds, follow them, and browse posts — all from the terminal.

## Prerequisites

- [Go 1.23+](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)

## Installation

```bash
go install github.com/YOUR_USERNAME/bootDev_Gator@latest
```

After running this, the `gator` binary will be available on your `$PATH`. You no longer need the Go toolchain to run the program.

## Configuration

Gator reads its config from `~/.gatorconfig.json`. Create this file manually before running any commands:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace `username`, `password`, and `gator` (the database name) with your own Postgres credentials. The `current_user_name` field is managed automatically by the `login` and `register` commands.

## Usage

### User management

```bash
# Register a new user (also logs you in)
gator register <name>

# Switch to an existing user
gator login <name>

# List all registered users
gator users
```

### Feed management

```bash
# Add a new RSS feed (requires login)
gator addfeed <name> <url>

# List all feeds in the database
gator feeds

# Follow an existing feed by URL (requires login)
gator follow <url>

# List feeds you are following
gator following

# Unfollow a feed by URL (requires login)
gator unfollow <url>
```

### Aggregation

```bash
# Start the aggregator loop
# <interval> is a Go duration string: 30s, 1m, 5m, etc.
# <limit>    is how many feeds to fetch per tick
gator agg <interval> <limit>

# Example: fetch 10 feeds every 30 seconds
gator agg 30s 10
```

The aggregator runs continuously until you stop it (`Ctrl+C`). It fetches new posts from your followed feeds on the given interval.

### Browsing posts

```bash
# Browse recent posts from your followed feeds (requires login)
# Defaults to 2 posts; pass a number to see more
gator browse [limit]

# Example: show the last 10 posts
gator browse 10
```

### Reset

```bash
# Delete all users and their data (useful for development/testing)
gator reset
```