import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter, Trend } from 'k6/metrics';

// Custom metrics
const rateLimitedRate = new Rate('rate_limited_requests');
const successfulRequests = new Counter('successful_requests');
const rateLimitedRequests = new Counter('rate_limited_requests_total');

// Spike test - sudden traffic increase
export const options = {
  stages: [
    { duration: '10s', target: 5 },   // Normal load
    { duration: '30s', target: 50 },  // Spike to 50 users
    { duration: '10s', target: 5 },   // Back to normal
    { duration: '10s', target: 0 },   // Ramp down
  ],
  thresholds: {
    'http_req_duration': ['p(95)<1000'],
    'rate_limited_requests': ['rate>0.5'], // Expect high rate limiting during spike
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  const apiKey = `spike-user-${__VU}`;
  
  const params = {
    headers: {
      'X-API-Key': apiKey,
    },
  };

  const response = http.get(`${BASE_URL}/api/v1/product`, params);

  check(response, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
  });

  if (response.status === 200) {
    successfulRequests.add(1);
    rateLimitedRate.add(0);
  } else if (response.status === 429) {
    rateLimitedRequests.add(1);
    rateLimitedRate.add(1);
  }

  sleep(0.5); // Faster requests during spike test
}

export function handleSummary(data) {
  console.log('\n=== SPIKE TEST SUMMARY ===');
  console.log(`Total Requests: ${data.metrics.http_reqs.values.count}`);
  console.log(`Successful: ${data.metrics.successful_requests?.values.count || 0}`);
  console.log(`Rate Limited: ${data.metrics.rate_limited_requests_total?.values.count || 0}`);
  console.log(`Rate Limited %: ${((data.metrics.rate_limited_requests?.values.rate || 0) * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log('========================\n');
  
  return {
    'spike-test-summary.json': JSON.stringify(data),
  };
}