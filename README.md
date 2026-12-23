# Todo Application

A todo API in Go, made of two small services.

| Service | Work | Saves data in |
| --- | --- | --- |
| **auth** | Register, login, logout | SQLite |
| **todo** | Create, list, get, update and delete todos | SQLite |

Both services also use **Valkey**: for logged-out tokens and to cache todo lists.

```
                    ┌──> auth service ──> SQLite (users)
client ──> ingress ─┤         └────────> Valkey (logged-out tokens)
                    └──> todo service ──> Valkey (logged-out tokens, todo lists)
                              └────────> SQLite (todos)
```

Inside a service, each request goes: `transport -> endpoint -> service -> repository` (go-kit style).

## Folders

```
api/          Swagger files, served with Swagger UI
cmd/          main.go of each service
internal/     code: auth, todo, and shared (used by both)
features/     Gherkin features
e2e/          test that runs the features against the API
loadtest/     k6 load test
deploy/       Kubernetes files and deploy script
docs/         user stories and load test notes
```

## Run on Kubernetes (k3d)

You need Docker Desktop (running), k3d and kubectl.

```powershell
powershell -ExecutionPolicy Bypass -File deploy/deploy.ps1
```

Then open:

- Auth API: http://localhost:8080/docs/auth/
- Todo API: http://localhost:8080/docs/todo/

To try it: register, log in, copy the token, click **Authorize** in the Todo API page and paste it.

Delete everything, including the saved data:

```powershell
k3d cluster delete todo
```

## Run with Docker Compose

Copy `.env.example` to `.env`, write a `JWT_SECRET` of 32 characters or more, then:

```powershell
docker compose up --build
```

Auth is on http://localhost:8081/docs/auth/ and todo is on http://localhost:8082/docs/todo/.

## APIs

| Method | URL | Work | Needs token |
| --- | --- | --- | --- |
| POST | /auth/register | Create an account | No |
| POST | /auth/login | Get a token (works for 1 hour) | No |
| GET | /auth/me | See my account | Yes |
| POST | /auth/logout | Stop the token | Yes |
| POST | /todos | Create a todo | Yes |
| GET | /todos | See all my todos | Yes |
| GET | /todos/{id} | See one todo | Yes |
| PATCH | /todos/{id} | Update a todo | Yes |
| DELETE | /todos/{id} | Delete a todo | Yes |

## Tests

Unit and e2e tests. These start everything they need, so Docker is not required:

```powershell
go test ./...
```

The same e2e tests against the app running on k3d:

```powershell
$env:AUTH_URL='http://localhost:8080'; $env:TODO_URL='http://localhost:8080'; go test ./e2e -count=1; Remove-Item Env:AUTH_URL, Env:TODO_URL
```

Load tests: see [docs/load-testing.md](docs/load-testing.md).

## Good to know

- Each service runs as one pod, because SQLite is a single file.
- A user can only see their own todos. Someone else's todo gives 404.
- If Valkey is down, logged-in requests fail with 500, because we cannot check if the token was logged out.
- A cached todo list lives for at most 30 seconds and is removed on every change.
- An update cannot remove a due date, only change it.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org).
