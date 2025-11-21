import http from 'k6/http';
import {sleep} from 'k6';
import {SharedArray} from 'k6/data';
import encoding from 'k6/encoding';

// Load pre-compressed payloads (run generate-payloads.js first)
const payloads = new SharedArray('payloads', function() {
  try {
    return JSON.parse(open('./payloads.json'));
  } catch (e) {
    console.error('Error loading payloads.json. Run: node generate-payloads.js first');
    return [];
  }
});

// Load test configuration
export const options = {
  scenarios: {
    // Stress test: Push to 5,000 users to find breaking point (5 min total)
    sustained_load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 1000 },   // Quick ramp to 1000
        { duration: '1m', target: 2000 },    // Ramp to 3000
        { duration: '1m', target: 2000 },    // Ramp to 5000
        { duration: '6h', target: 2000 },    // Sustain 5000 users
        { duration: '30s', target: 0 },      // Quick ramp down
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],  // Less than 1% errors
  },
};

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// Main test function
export default function() {
  if (payloads.length === 0) {
    console.error('No payloads loaded. Run: node generate-payloads.js');
    return;
  }

  // Pick a random pre-compressed payload
  const base64Payload = payloads[Math.floor(Math.random() * payloads.length)];

  // Decode base64 to get raw gzipped bytes
  const gzippedData = encoding.b64decode(base64Payload, 'std', 'b');

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Content-Encoding': 'gzip',
    },
    timeout: '10s',
  };

  const response = http.post(`${BASE_URL}/i`, gzippedData, params);

  // Log errors only
  if (response.status !== 200) {
    console.error(`Error: Status ${response.status}, Body: ${response.body}`);
  }

  // Sleep 5 seconds to simulate replay batch interval
  sleep(5);
}

// Setup function - runs once before test
export function setup() {
  console.log(`Starting load test against ${BASE_URL}`);
  return { startTime: Date.now() };
}

// Teardown function - runs once after test
export function teardown(data) {
  const duration = (Date.now() - data.startTime) / 1000;
  console.log(`Test completed in ${duration.toFixed(2)} seconds`);
}
