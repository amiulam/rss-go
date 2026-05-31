# gator (RSS CLI)

`gator` is a small CLI for managing RSS feeds, following feeds, and aggregating posts into a local Postgres database.

## Prerequisites

You’ll need:

- **Go** (to build/install the CLI)
- **PostgreSQL** (to store users/feeds/follows/posts)

> Note: Go programs compile to a **static binary**. After you `go build` or `go install`, you can run `gator` without using `go run` (and without needing to run it from the repo directory).

## Install

From this repository root:

```sh
go install
```

This installs the `gator` binary into your Go bin directory (commonly `~/go/bin`). Ensure that directory is on your `PATH`.

To verify:

```sh
gator
```

## Database setup

1. Start Postgres.
2. Create a database (example: `gator`).
3. Apply migrations with `goose`.

This project stores migrations in `sql/schema/`.

Example:

```sh
goose -dir sql/schema postgres "postgres://postgres:password@localhost:5432/gator" up
```

## Config file

`gator` reads a JSON config file from your home directory:

- `~/.gatorconfig.json`

Example contents:

```json
{
  "db_url": "postgres://postgres:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` is your Postgres connection string.
- `current_user_name` is set automatically when you `login`.

## Usage

During development you can run commands via:

```sh
go run . <command> [args...]
```

For normal usage (after `go install`), run:

```sh
gator <command> [args...]
```

### Common commands

Register and login:

```sh
gator register <name>
gator login <name>
```

Add a feed (must be logged in):

```sh
gator addfeed <name> <url>
```

Follow/unfollow a feed URL (must be logged in):

```sh
gator follow <url>
gator unfollow <url>
```

List followed feeds:

```sh
gator following
```

Run the aggregator (long-running loop):

```sh
gator agg 1m
```

This continuously fetches RSS feeds and stores posts in the database. Stop with **Ctrl+C**.

Browse posts from feeds you follow (optional limit, default 2):

```sh
gator browse
gator browse 10
```

Reset (dangerous; deletes users and clears current user):

```sh
gator reset
```