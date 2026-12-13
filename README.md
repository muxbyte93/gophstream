# gophstream project

## Local configuration

Copy .env.example to .env. Set a new local POSTGRES_PASSWORD and DATABASE_URI for the same database credentials; set JWT_SIGNING_KEY if testing code that uses it. Do not use any of the historical values. Exported variables take precedence. DATABASE_URI (or -d) is required. The Docker Compose stack is intended for local development, not a publicly exposed service. Restarting an existing PostgreSQL container with a new environment variable does not rotate passwords in an existing database; change the database password separately when needed.
