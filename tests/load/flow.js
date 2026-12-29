import http from 'k6/http';
import { check, sleep } from 'k6';

const profiles = {
  smoke: { vus: 1, duration: '5s' },
  load: { vus: 10, duration: '20s' },
  stress: { stages: [{ duration: '10s', target: 20 }, { duration: '10s', target: 60 }, { duration: '5s', target: 0 }] },
  spike: { stages: [{ duration: '2s', target: 80 }, { duration: '5s', target: 80 }, { duration: '3s', target: 1 }] },
  soak: { vus: 5, duration: __ENV.SOAK_DURATION || '5m' },
};

export const options = {
  ...profiles[__ENV.PROFILE],
  summaryTrendStats: ['avg', 'p(95)', 'p(99)', 'max'],
  thresholds: { checks: ['rate==1'], http_req_failed: ['rate==0'], http_reqs: ['count>0'] },
};

export default function () {
  const res = http.get('http://gateway:9090/hello', { timeout: '3s' });
  check(res, {
    status: r => r.status === 200,
    flow: r => r.headers['X-Flow'] === 'complete',
    greeting: r => r.body === '{"message":"Hello, GoWrench!"}',
  });
  sleep(0.05);
}
