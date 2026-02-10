  import http from 'k6/http';
  import { check, sleep } from 'k6';
  import { Counter } from 'k6/metrics';

  const clientASuccess = new Counter('client_a_success');
  const clientBSuccess = new Counter('client_b_success');
  const clientCSuccess = new Counter('client_c_success');
  const clientARateLimited = new Counter('client_a_rate_limited');
  const clientBRateLimited = new Counter('client_b_rate_limited');
  const clientCRateLimited = new Counter('client_c_rate_limited');

  export const options = {
    scenarios: {
      clientA: {
        executor: 'constant-vus',
        vus: 5,
        duration: '2m',
        tags: { client: 'A' },
        exec: 'clientA',
      },
      clientB: {
        executor: 'constant-vus',
        vus: 3,
        duration: '2m',
        tags: { client: 'B' },
        exec: 'clientB',
      },
      clientC: {
        executor: 'constant-vus',
        vus: 2,
        duration: '2m',
        tags: { client: 'C' },
        exec: 'clientC',
      },
    },
    thresholds: {
      'http_req_duration{client:A}': ['p(95)<500'],
      'http_req_duration{client:B}': ['p(95)<500'],
      'http_req_duration{client:C}': ['p(95)<500'],
    },
  };

  const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

  export function clientA() {
    const response = http.get(`${BASE_URL}/api/v1/product`, {
      headers: { 'X-API-Key': 'client-a' },
      tags: { client: 'A' },
    });

    check(response, {
      'client A - status OK': (r) => r.status === 200 || r.status === 429,
    });

    if (response.status === 200) {
      clientASuccess.add(1);
    } else if (response.status === 429) {
      clientARateLimited.add(1);
    }

  }

  export function clientB() {
    const response = http.get(`${BASE_URL}/api/v1/product`, {
      headers: { 'X-API-Key': 'client-b' },
      tags: { client: 'B' },
    });

    check(response, {
      'client B - status OK': (r) => r.status === 200 || r.status === 429,
    });

    if (response.status === 200) {
      clientBSuccess.add(1);
    } else if (response.status === 429) {
      clientBRateLimited.add(1);
    }

  }

  export function clientC() {
    const response = http.get(`${BASE_URL}/api/v1/product`, {
      headers: { 'X-API-Key': 'client-c' },
      tags: { client: 'C' },
    });

    check(response, {
      'client C - status OK': (r) => r.status === 200 || r.status === 429,
    });

    if (response.status === 200) {
      clientCSuccess.add(1);
    } else if (response.status === 429) {
      clientCRateLimited.add(1);
    }

  }

  export function handleSummary(data) {
    console.log('\n=== MULTI-CLIENT TEST SUMMARY ===');
    console.log('\nClient A (Heavy Usage):');
    console.log(`  Successful: ${data.metrics.client_a_success?.values.count || 0}`);
    console.log(`  Rate Limited: ${data.metrics.client_a_rate_limited?.values.count || 0}`);
    
    console.log('\nClient B (Moderate Usage):');
    console.log(`  Successful: ${data.metrics.client_b_success?.values.count || 0}`);
    console.log(`  Rate Limited: ${data.metrics.client_b_rate_limited?.values.count || 0}`);
    
    console.log('\nClient C (Light Usage):');
    console.log(`  Successful: ${data.metrics.client_c_success?.values.count || 0}`);
    console.log(`  Rate Limited: ${data.metrics.client_c_rate_limited?.values.count || 0}`);
    
    console.log('\nTotal Requests: ' + data.metrics.http_reqs.values.count);
    console.log('=================================\n');

    return {
      'multi-client-summary.json': JSON.stringify(data),
    };
  }