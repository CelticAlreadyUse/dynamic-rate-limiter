import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter } from 'k6/metrics';

const successReq = new Counter('success_requests');
const rateLimitedReq = new Counter('rate_limited_requests');

export const options = {
  scenarios: {
    soak_test: {
      executor: 'constant-vus',
      vus: 10,                 // steady load
      duration: '30m',         // SOAK duration
    },
  },
  thresholds: {
    'http_req_duration': ['p(95)<500'],
  }
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API_KEY = __ENV.API_KEY || 'soak-client';

export default function () {
  const res = http.get(`${BASE_URL}/api/v1/product`, {
    headers: {
      'X-API-Key': API_KEY,
    },
  });

  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
  });

  if (res.status === 200) {
    successReq.add(1);
  } else if (res.status === 429) {
    rateLimitedReq.add(1);
  }

  // Steady pacing (no burst)
  sleep(1);
}
