import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '15s', target: 20 },
    { duration: '30s', target: 50 },
    { duration: '15s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<250'],
    http_req_failed: ['rate<0.05'],
  },
};

const BASE_URL = __ENV.GATEFLOW_URL || 'http://127.0.0.1:8000';
const PROJECT_SLUG = __ENV.PROJECT_SLUG || 'demo-api';
const API_KEY = __ENV.API_KEY || 'gf_live_replace_me';

export default function () {
  const res = http.get(`${BASE_URL}/api/gw/${PROJECT_SLUG}/ping`, {
    headers: {
      Authorization: `Bearer ${API_KEY}`,
    },
  });

  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    'has X-Request-Id': (r) => Boolean(r.headers['X-Request-Id']),
  });

  sleep(0.1);
}
