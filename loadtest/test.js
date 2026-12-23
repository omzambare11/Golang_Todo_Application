// k6 load test for the complete API.
// Choose the test with TYPE: smoke, load, stress, spike or soak.
//   k6 run -e TYPE=load loadtest/test.js

import http from 'k6/http';
import { check, sleep } from 'k6';

const AUTH_URL = __ENV.AUTH_URL || 'http://localhost:8080';
const TODO_URL = __ENV.TODO_URL || 'http://localhost:8080';
const TYPE = __ENV.TYPE || 'smoke';
const PASSWORD = 'password123';
const USERS = 10; // accounts shared by the virtual users

// Each line: how long, and how many virtual users at the end of it
const TESTS = {
  smoke: [['10s', 1]],
  load: [['10s', 20], ['40s', 20], ['10s', 0]],
  stress: [['15s', 50], ['15s', 100], ['20s', 150], ['10s', 0]],
  spike: [['10s', 5], ['5s', 150], ['20s', 150], ['5s', 5], ['10s', 0]],
  soak: [['30s', 20], ['10m', 20], ['30s', 0]],
};
if (!TESTS[TYPE]) throw new Error(`TYPE must be one of: ${Object.keys(TESTS).join(', ')}`);

export const options = {
  scenarios: {
    todos: {
      exec: 'todoFlow',
      executor: 'ramping-vus',
      startVUs: 1,
      stages: TESTS[TYPE].map(([duration, target]) => ({ duration, target })),
    },
    // Password hashing is slow on purpose, so login gets its own small test.
    auth: {
      exec: 'authFlow',
      executor: 'constant-vus',
      vus: TYPE === 'smoke' ? 1 : 3,
      duration: TYPE === 'soak' ? '11m' : TYPE === 'smoke' ? '10s' : '50s',
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    'http_req_duration{scenario:todos}': ['p(95)<500'],
    'http_req_duration{scenario:auth}': ['p(95)<1500'],
  },
};

function call(method, url, body, token, name, status) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = http.request(method, url, body ? JSON.stringify(body) : null, {
    headers,
    tags: { name },
    responseCallback: http.expectedStatuses(status), // a 401 we ask for is not a failure
  });
  check(res, { [`${name} gives ${status}`]: (r) => r.status === status });
  return res;
}

function newLogin(email) {
  const user = { email, password: PASSWORD };
  call('POST', `${AUTH_URL}/auth/register`, user, null, 'register', 201);
  return call('POST', `${AUTH_URL}/auth/login`, user, null, 'login', 200).json('token');
}

// Runs once before the test and gives the tokens to all virtual users.
export function setup() {
  const run = Date.now();
  return Array.from({ length: USERS }, (_, i) => newLogin(`load-${run}-${i}@example.com`));
}

export function todoFlow(tokens) {
  const token = tokens[__VU % tokens.length];
  const list = `${TODO_URL}/todos`;

  const id = call('POST', list, { title: 'Load test' }, token, 'create', 201).json('id');
  const one = `${list}/${id}`;
  call('GET', list, null, token, 'list', 200);
  call('GET', one, null, token, 'get', 200);
  call('PATCH', one, { completed: true }, token, 'update', 200);
  call('DELETE', one, null, token, 'delete', 204);

  // Wrong requests should also be answered fast
  call('GET', one, null, token, 'get deleted', 404);
  call('POST', list, { title: '' }, token, 'create without title', 400);
  call('GET', list, null, null, 'list without login', 401);
  sleep(1);
}

export function authFlow() {
  const token = newLogin(`auth-${Date.now()}-${__VU}-${__ITER}@example.com`);
  call('GET', `${AUTH_URL}/auth/me`, null, token, 'me', 200);
  call('POST', `${AUTH_URL}/auth/logout`, null, token, 'logout', 204);
  call('GET', `${AUTH_URL}/auth/me`, null, token, 'me after logout', 401);
  sleep(1);
}
