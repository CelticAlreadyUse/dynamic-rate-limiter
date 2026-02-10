import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

const requests = new Counter('requests');
const success = new Counter('success');
const rateLimited = new Counter('rate_limited');
const latency = new Trend('latency');

export const options = {
  scenarios: {
    steady: {
      executor: 'constant-vus',
      vus: 2,
      duration: '60s',
      exec: 'steadyTraffic',
      tags: { phase: 'steady' },
    },

    burst: {
      executor: 'ramping-arrival-rate',
      startRate: 5,
      timeUnit: '1s',
      preAllocatedVUs: 5,
      maxVUs: 15,
      stages: [
        { target: 100, duration: '2s' },
        { target: 100, duration: '3s' },
        { target: 0, duration: '2s' },
      ],
      startTime: '70s',
      exec: 'burstTraffic',
      tags: { phase: 'burst' },
    },
  },

  thresholds: {
    'http_req_duration{phase:steady}': ['p(95)<300'],
    'http_req_duration{phase:burst}': ['p(95)<800'],
    'rate_limited': ['count<500'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API_KEY = 'token-bucket-client-1'; 

function hitEndpoint(tag) {
  const res = http.get(`${BASE_URL}/api/v1/product`, {
    headers: {
      'X-API-Key': API_KEY,
    },
    tags: { phase: tag },
  });

  requests.add(1);
  latency.add(res.timings.duration);

  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
  });

  if (res.status === 200) {
    success.add(1);
  } else if (res.status === 429) {
    rateLimited.add(1);
  }
}

export function steadyTraffic() {
  hitEndpoint('steady');
  sleep(1);
}

export function burstTraffic() {
  hitEndpoint('burst');
}

export function handleSummary(data) {
  const total = data.metrics.requests?.values.count || 0;
  const ok = data.metrics.success?.values.count || 0;
  const limited = data.metrics.rate_limited?.values.count || 0;

  const summary = {
    total_requests: total,
    success: ok,
    rate_limited: limited,
    success_rate: total > 0 ? ((ok / total) * 100).toFixed(2) : 0,
    avg_latency: data.metrics.latency?.values.avg?.toFixed(2) || 0,
    p95_latency: data.metrics.latency?.values['p(95)']?.toFixed(2) || 0,
  };

  console.log('\n=== TOKEN BUCKET BURST TEST SUMMARY ===');
  console.log(`Total Requests : ${summary.total_requests}`);
  console.log(`Success        : ${summary.success} (${summary.success_rate}%)`);
  console.log(`Rate Limited   : ${summary.rate_limited}`);
  console.log(`Avg Latency    : ${summary.avg_latency} ms`);
  console.log(`P95 Latency    : ${summary.p95_latency} ms`);

  if (parseFloat(summary.success_rate) > 70) {
    console.log('✓ Token bucket absorbs short burst correctly');
  } else {
    console.log('⚠ Token bucket exhausted as expected under sustained load');
  }

  console.log('======================================\n');

  return {
    'token-bucket-summary.json': JSON.stringify(summary, null, 2),
  };
}
