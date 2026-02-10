import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter, Trend } from 'k6/metrics';

const rateLimitedRate = new Rate('rate_limited_requests');
const successfulRequests = new Counter('successful_requests');
const rateLimitedRequests = new Counter('rate_limited_requests_total');
const requestDuration = new Trend('request_duration');

export const options = {
  stages: [
    { duration: '30s', target: 10 },
    { duration: '1m', target: 10 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.1'],
    rate_limited_requests: ['rate<0.5'], 
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8081';

export default function () {
  const apiKey = `user-${__VU}`;

  const params = {
    headers: {
      'X-API-Key': apiKey,
      'Content-Type': 'application/json',
    },
  };

  const response = http.get(`${BASE_URL}/api/v1/product`, params);

  requestDuration.add(response.timings.duration);
  check(response, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    'has rate limit header': (r) =>
      r.headers['X-Ratelimit-Limit'] !== undefined,
  });

  if (response.status === 200) {
    successfulRequests.add(1);
    rateLimitedRate.add(0);
  } else if (response.status === 429) {
    rateLimitedRequests.add(1);
    rateLimitedRate.add(1);

    console.log(
      `[VU ${__VU}] Rate limited! Retry-After: ${response.headers['Retry-After'] || 'N/A'}`
    );
  }

  sleep(1);
}

export function handleSummary(data) {
  return {
    'summary.json': JSON.stringify(data, null, 2),
    stdout: textSummary(data),
  };
}

function textSummary(data) {
  const metrics = data.metrics;

  const totalRequests = metrics.http_reqs?.values.count || 0;
  const successCount = metrics.successful_requests?.values.count || 0;
  const rateLimitedCount =
    metrics.rate_limited_requests_total?.values.count || 0;
  const rateLimitedPercent =
    (metrics.rate_limited_requests?.values.rate || 0) * 100;

  const duration = metrics.http_req_duration?.values || {};

  return `
  Test Results Summary
  ====================

  Total Requests: ${totalRequests}
  Successful (200): ${successCount}
  Rate Limited (429): ${rateLimitedCount}
  Rate Limited %: ${rateLimitedPercent.toFixed(2)}%

  Response Times:
    Avg: ${(duration.avg || 0).toFixed(2)} ms
    Min: ${(duration.min || 0).toFixed(2)} ms
    Max: ${(duration.max || 0).toFixed(2)} ms
    p95: ${(duration['p(95)'] || 0).toFixed(2)} ms
    p99: ${(duration['p(99)'] || 0).toFixed(2)} ms

  Virtual Users:
    Max: ${metrics.vus_max?.values.max || 0}
    Current: ${metrics.vus?.values.value || 0}
`;
}
