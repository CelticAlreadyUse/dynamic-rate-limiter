import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter, Gauge } from 'k6/metrics';

// Custom metrics
const rateLimitedRate = new Rate('rate_limited_requests');
const successfulRequests = new Counter('successful_requests');
const errorRate = new Rate('error_rate');
const activeVUs = new Gauge('active_virtual_users');

// Stress test - gradually increase load to find breaking point
export const options = {
  stages: [
    { duration: '1m', target: 20 },   // Warm up
    { duration: '2m', target: 50 },   // Increase load
    { duration: '2m', target: 100 },  // Push harder
    { duration: '2m', target: 150 },  // Even more
    { duration: '1m', target: 0 },    // Recovery
  ],
  thresholds: {
    'http_req_duration': ['p(95)<2000'],      // 95% under 2s
    'http_req_failed{status:500}': ['rate<0.01'], // Less than 1% server errors
    'error_rate': ['rate<0.05'],              // Less than 5% errors (excluding 429)
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  activeVUs.add(__VU);
  
  const apiKey = `stress-user-${__VU}`;
  
  const params = {
    headers: {
      'X-API-Key': apiKey,
    },
    timeout: '10s',
  };

  const response = http.get(`${BASE_URL}/api/v1/product`, params);

  const isSuccess = check(response, {
    'status is 200': (r) => r.status === 200,
    'status is 429': (r) => r.status === 429,
    'status is not 500': (r) => r.status !== 500,
    'response time OK': (r) => r.timings.duration < 3000,
  });

  if (response.status === 200) {
    successfulRequests.add(1);
    rateLimitedRate.add(0);
    errorRate.add(0);
  } else if (response.status === 429) {
    rateLimitedRate.add(1);
    errorRate.add(0);
  } else {
    // Any other status is an error
    errorRate.add(1);
    console.log(`[VU ${__VU}] Error: ${response.status} - ${response.body}`);
  }

  sleep(0.3);
}

export function handleSummary(data) {
  const summary = {
    test_type: 'stress',
    total_requests: data.metrics.http_reqs.values.count,
    successful: data.metrics.successful_requests?.values.count || 0,
    rate_limited: data.metrics.rate_limited_requests?.values.rate || 0,
    errors: data.metrics.error_rate?.values.rate || 0,
    max_vus: data.metrics.vus_max.values.max,
    response_time: {
      avg: data.metrics.http_req_duration.values.avg,
      p95: data.metrics.http_req_duration.values['p(95)'],
      p99: data.metrics.http_req_duration.values['p(99)'],
      max: data.metrics.http_req_duration.values.max,
    },
  };

  console.log('\n=== STRESS TEST SUMMARY ===');
  console.log(JSON.stringify(summary, null, 2));
  console.log('===========================\n');

  return {
    'stress-test-summary.json': JSON.stringify(data),
  };
}