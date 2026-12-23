# Load testing

We use [k6](https://k6.io). There is one script, `loadtest/test.js`, with five test types.

| Type | What it checks | Most users at once | Time |
| --- | --- | --- | --- |
| smoke | Does everything work? | 1 | 10 sec |
| load | A normal busy day | 20 | 1 min |
| stress | More and more users | 150 | 1 min |
| spike | Sudden jump in users | 150 | 50 sec |
| soak | Does it stay healthy for a long time? | 20 | 11 min |

Three more users (one in smoke) test the auth service at the same time.

## What each user does

- **Todo users:** create, list, get, update and delete a todo. They also send wrong requests: a deleted todo (404), an empty title (400) and no login (401).
- **Auth users:** register, log in, see the account, log out, and check that the old token stops working.

## Pass limits

- More than 99% of checks pass.
- Less than 1% of requests fail.
- 95% of todo requests take less than 500 ms.
- 95% of auth requests take less than 1500 ms. Password hashing is slow on purpose, for safety.

## How to run

Deploy the app first (see the README), then choose a type:

```powershell
k6 run -e TYPE=load loadtest/test.js
```

For Docker Compose, add the two addresses:

```powershell
k6 run -e TYPE=load -e AUTH_URL=http://localhost:8081 -e TODO_URL=http://localhost:8082 loadtest/test.js
```

## Results

On k3d on a laptop (8 CPUs and 8 GB memory for Docker), 23 December 2026. k6 ran on the same laptop.

| Type | Requests | Requests per second | Failed | Todo p95 | Auth p95 | Result |
| --- | --- | --- | --- | --- | --- | --- |
| smoke | 145 | 12 | 0 | 8 ms | 86 ms | Pass |
| load | 8,426 | 137 | 0 | 11 ms | 104 ms | Pass |
| stress | 30,492 | 489 | 0 | 166 ms | 154 ms | Pass |
| spike | 19,307 | 370 | 0 | 360 ms | 152 ms | Pass |
| soak | 104,884 | 158 | 0 | 11 ms | 106 ms | Pass |

p95 means 95% of requests were faster than this time.

In the 11-minute soak test nothing failed and no pod restarted.

With 150 users the todo service gets slower but does not fail. A likely reason is that SQLite handles one request at a time in each service.
