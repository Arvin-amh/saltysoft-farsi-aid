# SaltySoft FarsiAid

FarsiAid is a team project for Persian text processing. The application integrates Persian language tooling into a Django site. The archived work includes the team’s Go service for token handling, Finglish input, trie lookup, and frequency-based ordering, plus the RabbitMQ integration with Django.

- **Implementation** · Django, Go, and RabbitMQ

## What it does

- Routes Persian language requests from Django to a Go worker through RabbitMQ and returns ranked results.
- Loads dictionary and frequency data into trie-based lookup structures, with token processing and Finglish support.
- Includes the team’s integrated Django routes, templates, database components, Go tests, and a containerized service layout.

## Layout

- `course-integration/` is the integrated Django application from the shared integration repository. The team’s integration appears in `course-integration/src/group9/`.
- `team-service/` holds the team’s Compose file and its Django and Go services. Open `team-service/DinD/` for the trie, request handling, worker, and Go tests.
- For development history and attribution, see the [integration repository](https://github.com/MajidNami/Software-Engineering-1403-01_G2) and the [team service repository](https://github.com/moeinEN/KirForDuck).

## Local development

Use Docker Compose for the service stack or the versions specified by the Go and Python dependency files for independent work. Create a test database and supply `DATABASE_URL` and the Django settings through your local environment. The Compose services are RabbitMQ, Django, and the Go worker. Check the Compose build paths and the Django setup notes before a first run.

Run Go tests with `go test ./...` from `team-service/DinD/` after installing the module’s dependencies. With the development broker and database configured, verify that a sample Persian or Finglish query reaches the worker and returns a ranked response through Django.
