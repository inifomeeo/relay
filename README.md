# Gator

Relay is a command-line RSS feed aggregator written in Go. It allows users to register, follow RSS feeds, collect posts, and browse the latest posts from their followed feeds.

## Requirements

Before running Relay, make sure you have installed:

- [Go](https://go.dev/doc/install)
- [PostgreSQL](https://www.postgresql.org/download/)

## Installation

Install Relay using `go install`:

```bash
go install github.com/inifomeeo/relay@latest
```

Make sure your Go binary directory is in your PATH.

You can check that the installation worked with:

```bash
relay
```

## Configuration

Relay uses a configuration file located at:

```text
~/.relayconfig.json
```

Create the file with the following structure:

```json
{
  "db_url": "postgres://postgres:password@localhost:5432/relay?sslmode=disable",
  "current_user_name": ""
}
```

Replace `postgres`, `password`, and `relay` with your PostgreSQL username, password, and database name.

The application updates `current_user_name` when you register or log in.

## Database setup

Create a PostgreSQL database:

```bash
createdb relay
```

Run the database migrations using Goose:

```bash
goose -dir sql/schema postgres "postgres://postgres:password@localhost:5432/relay?sslmode=disable" up
```

Replace the connection details with your own PostgreSQL credentials.

## Running Relay

Register a new user:

```bash
relay register <username>
```

Log in as an existing user:

```bash
relay login <username>
```

Add an RSS feed:

```bash
relay addfeed <feed_name> <feed_url>
```

List all registered feeds:

```bash
relay feeds
```

Follow an existing feed:

```bash
relay follow <feed_url>
```

See the feeds you are following:

```bash
relay following
```

Start collecting posts:

```bash
relay agg 1m
```

Browse your latest posts (defaults to 2):

```bash
relay browse
```

Browse a specific number of posts:

```bash
relay browse 10
```

## Available commands

| Command | Description |
|---|---|
| `register <username>` | Register a new user |
| `login <username>` | Log in as an existing user |
| `addfeed <name> <url>` | Add and follow a feed |
| `feeds` | List all feeds |
| `follow <url>` | Follow an existing feed |
| `following` | List feeds you follow |
| `agg <duration>` | Continuously fetch feeds |
| `browse [limit]` | Browse your latest posts |
