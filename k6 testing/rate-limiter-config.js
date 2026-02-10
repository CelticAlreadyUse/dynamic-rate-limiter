import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
    stages: [
        { duration: '10s', target: 5 },  
        { duration: '20s', target: 5 },  
        { duration: '10s', target: 0 },  
    ],
};

const BASE_URL = 'http://localhost:8080/api/v1/config';

export default function () {
    let payload = JSON.stringify({
        client_id: `client-${Math.floor(Math.random() * 1000)}`,
        limit: 100,
        burst: 20,
        window_seconds: 60
    });

    let headers = { 'Content-Type': 'application/json' };

    let createRes = http.post(BASE_URL, payload, { headers });
    check(createRes, {
        'Create status 201': (r) => r.status === 201,
        'Create has client_id': (r) => r.json().client_id !== undefined,
    });

    let clientID = createRes.json().client_id;
    let getRes = http.get(`${BASE_URL}/${clientID}`);
    check(getRes, {
        'Get status 200': (r) => r.status === 200,
        'Get limit correct': (r) => r.json().limit === 100,
    });

    let updatePayload = JSON.stringify({ limit: 200, burst: 50 });
    let updateRes = http.put(`${BASE_URL}/${clientID}`, updatePayload, { headers });
    check(updateRes, {
        'Update status 200': (r) => r.status === 200,
        'Update limit 200': (r) => r.json().limit === 200,
    });
    let listRes = http.get(BASE_URL);
    check(listRes, {
        'List status 200': (r) => r.status === 200,
        'List has configs': (r) => r.json().total > 0,
    });
    let deleteRes = http.del(`${BASE_URL}/${clientID}`);
    check(deleteRes, {
        'Delete status 200': (r) => r.status === 200,
        'Delete message ok': (r) => r.json().message.includes('deleted successfully'),
    });

    sleep(1);
}
