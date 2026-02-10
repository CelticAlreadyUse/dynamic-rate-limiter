import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 1,
  iterations: 20, 
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const CLIENT_KEY = __ENV.CLIENT_KEY || 'config-test-client';

const MAX_REQUESTS = Number(__ENV.MAX_REQUESTS || 100);
const WINDOW_SECONDS = Number(__ENV.WINDOW_SECONDS || 60);
const BURST = Number(__ENV.BURST || 10);

export function setup() {
  const payload = JSON.stringify({
    client_id: CLIENT_KEY,
    max_requests: MAX_REQUESTS,
    window_seconds: WINDOW_SECONDS,
    burst: BURST,
    description: 'k6 config verification client',
  });

  const res = http.post(`${BASE_URL}/api/v1/config`, payload, {
    headers: { 'Content-Type': 'application/json' },
  });

  check(res, {
    'config created or already exists': (r) =>
      r.status === 201 || r.status === 400 || r.status === 409,
  });

  sleep(0.5);

  return { expectedLimit: MAX_REQUESTS + BURST };
}

export default function (data) {
  const res = http.get(`${BASE_URL}/api/v1/product`, {
    headers: {
      'X-API-Key': CLIENT_KEY,
    },
  });
  const limitHeader = Number(
    res.headers['X-RateLimit-Limit'] ||
      res.headers['X-Ratelimit-Limit'] ||
      res.headers['x-ratelimit-limit'] ||
      0,
  );
  check(res, {
    'limit header matches config': (r) =>
      limitHeader === data.expectedLimit,
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
  });

  sleep(0.1);
}

