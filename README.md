## Gator CLI

Gator is a simple RSS reader CLI. You can register users, add feeds, follow/unfollow feeds, aggregate new posts, and browse them from your terminal.

### Prerequisites

- **PostgreSQL**: running locally or accessible via a connection string
- **Go**: 1.21+ (any recent version should work)

Verify installations:

```bash
psql --version
go version
```

### Install

Install the CLI directly with `go install` (ensure your `GOBIN`/`GOPATH/bin` is on PATH):

```bash
go install github.com/Yusu-f/gator@latest
```

You can also run it from source during development:

```bash
go run . <command> [args]
```

### Configuration

Gator uses a JSON config file at `~/.gatorconfig.json` with two fields:

```json
{
  "db_url": "postgres://USER:PASSWORD@localhost:5432/DBNAME?sslmode=disable",
  "current_user_name": "your-username"
}
```

- **db_url**: Standard Postgres connection string
- **current_user_name**: The active user for commands that require authentication

The program reads this file on startup and some commands update it (e.g., setting the current user).

### Database Setup

Apply the SQL migrations in `sql/schema/` to your Postgres database (using your preferred tool). If you use goose, run something like:

```bash
# Example with goose (if you use it in your environment)
go install github.com/pressly/goose/v3/cmd/goose@latest
goose postgres "$DB_URL" up
```

Then generate database code (if you change SQL queries) with sqlc:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

### Common Commands

Below are some of the available commands. Run them via `go run .` or the installed `gator` binary.

- **register**: Create a new user

```bash
go run . register <username>
```

- **login**: Set the current user in the config file

```bash
go run . login <username>
```

- **addfeed**: Create a new feed owned by the current user

```bash
go run . addfeed <feed_name> <feed_url>
```

- **feeds**: List all feeds

```bash
go run . feeds
``;

- **follow**: Follow an existing feed by URL

```bash
go run . follow <feed_url>
```

- **following**: List feeds the current user follows

```bash
go run . following
```

- **agg**: Continuously aggregate new posts. Provide a duration between requests.

```bash
go run . agg 1m   # fetch next feed every 1 minute
```

- **browse**: Show recent posts for the current user (optional limit, default 2)

```bash
go run . browse         # shows 2 posts
go run . browse 10      # shows 10 posts
```

- **unfollow**: Unfollow a feed by URL

```bash
go run . unfollow <feed_url>
```

### Development

Track your changes with Git:

```bash
git init
git add -A
git commit -m "Initial commit"
```

Run the app locally:

```bash
go run . <command> [args]
```

### Troubleshooting

- Ensure the `db_url` points to a reachable Postgres instance and the database exists.
- If you edit SQL in `sql/queries/`, re-run `sqlc generate`.
- If aggregation runs but you don't see posts in `browse`, make sure you are following at least one feed and that the feed contains items with URLs.


