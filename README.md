# Gator

Gator is a command-line RSS feed aggregator written in Go. It allows users to register accounts, follow RSS feeds, collect posts, and browse them directly from the terminal.

## Requirements

Before installing Gator, make sure you have:

- [Go](https://go.dev/doc/install) 1.27.4 or later
- [PostgreSQL](https://www.postgresql.org/download/)

## Installation

Install Gator using `go install`:

```bash
go install github.com/arayakim/gator@latest
```

This installs the `gator` executable in your Go binary directory. Make sure that directory is included in your system's PATH.

You can now run Gator using:

```bash
gator
```

## Configuration

Gator uses a configuration file located at:

```text
~/.gatorconfig.json
```

Create the file with the following contents:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Change the database connection string if your PostgreSQL configuration differs.

## Database Setup

Create a PostgreSQL database named `gator`:

```sql
CREATE DATABASE gator;
```

Install Goose, the database migration tool:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Run the database migrations from the project directory:

```bash
goose -dir sql/schema postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up
```

This creates the tables required by Gator.

## Usage

### Register a user

```bash
gator register <username>
```

Creates a new user and automatically logs them in.

### Log in

```bash
gator login <username>
```

Switches the current user.

### List users

```bash
gator users
```

### Add a feed

```bash
gator addfeed <name> <url>
```

Adds a new RSS feed. The currently logged-in user automatically follows it.

### List feeds

```bash
gator feeds
```

Displays all registered feeds.

### Follow a feed

```bash
gator follow <url>
```

Follows an existing feed.

### List followed feeds

```bash
gator following
```

Displays the feeds followed by the current user.

### Collect posts

```bash
gator agg <duration>
```

Starts the feed aggregator, which periodically fetches feeds and saves new posts to the database.

For example:

```bash
gator agg 1m
```

This fetches feeds every minute. Keep the process running to continue collecting posts.

### Browse posts

```bash
gator browse
```

Displays the two most recent posts from feeds followed by the current user.

You can also specify how many posts to display:

```bash
gator browse 10
```

### Unfollow a feed

```bash
gator unfollow <url>
```

Stops following a feed.

### Reset the database

```bash
gator reset
```

Deletes all users and their associated data.

## Development

To run Gator directly from its source code during development:

```bash
go run .
```

To build a standalone executable:

```bash
go build
```

The resulting binary can run without requiring the Go toolchain on the target machine.

To run the tests:

```bash
go test ./...
```

## Technologies

- Go
- PostgreSQL
- SQL
- sqlc
- Goose
- RSS / XML
