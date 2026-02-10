import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Counter } from 'k6/metrics';

// Metrics
const rateLimitRemaining = new Trend('rate_limit_remaining');
const rateLimitLimit = new Trend('rate_limit_limit');
const rateLimitReset = new Trend('rate_limit_reset');
const rateLimitExceeded = new Counter('rate_limit_exceeded');

export const options = {
    vus: 5, // jumlah virtual users
    duration: '30s', // durasi test
    thresholds: {
        rate_limit_exceeded: ['count<1'], // pastikan tidak ada rate limit exceeded
    },
};

export default function () {
    const url = 'http://localhost:8084/api/v1/product';

    const headers = {
        'X-API-Key': 'client123', // ganti sesuai API key test-mu
        'Accept': 'application/json',
    };

    const res = http.get(url, { headers });

    // Cek status
    check(res, {
        'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    });

    // Ambil rate limit headers
    const limit = parseInt(res.headers['X-RateLimit-Limit'] || '0');
    const remaining = parseInt(res.headers['X-RateLimit-Remaining'] || '0');
    const reset = parseInt(res.headers['X-RateLimit-Reset'] || '0');

    // Simpan ke metrics
    rateLimitLimit.add(limit);
    rateLimitRemaining.add(remaining);
    rateLimitReset.add(reset);

    if (res.status === 429) {
        rateLimitExceeded.add(1);
        console.log(`Rate limit exceeded! Remaining: ${remaining}, Limit: ${limit}`);
    } else {
        console.log(`Allowed: Remaining ${remaining}/${limit}, Reset at ${reset}`);
    }

    sleep(1); // jeda 1 detik tiap request
}
