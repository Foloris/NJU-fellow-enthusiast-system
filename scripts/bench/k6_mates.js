import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  stages: [
    { duration: "10s", target: 20 },
    { duration: "20s", target: 50 },
    { duration: "10s", target: 0 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<200"],
  },
};

const BASE_URL = __ENV.BASE_URL || "http://127.0.0.1:8080";
const AUTH_TOKEN = __ENV.AUTH_TOKEN || "";

export default function () {
  const headers = AUTH_TOKEN ? { Cookie: `campus_token=${AUTH_TOKEN}` } : {};

  const mates = http.get(
    `${BASE_URL}/api/mates?campus=%E4%BB%99%E6%9E%97&page=1&pageSize=12`,
    { headers }
  );
  check(mates, {
    "mates status is 200": (r) => r.status === 200,
  });

  if (AUTH_TOKEN) {
    const me = http.get(`${BASE_URL}/api/auth/me`, { headers });
    check(me, {
      "auth me status is 200": (r) => r.status === 200,
    });
  }

  sleep(0.05);
}
