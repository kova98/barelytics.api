// Node.js script to generate pre-compressed test payloads
// Run: node generate-payloads.js

const fs = require('fs');
const zlib = require('zlib');

const CLIENT_ID = process.env.CLIENT_ID || '00000000-0000-0000-0000-000000000000';

const domains = ['example.com', 'test.com', 'demo.com'];
const paths = ['/', '/about', '/products', '/contact', '/blog', '/pricing'];
const referrers = ['', 'https://google.com', 'https://twitter.com', 'https://facebook.com'];
const userAgents = [
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36',
  'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36',
  'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15',
];
const eventNames = ['button_click', 'form_submit', 'signup', 'purchase', 'download'];

function randomElement(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

function uuidv4() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
    const r = Math.random() * 16 | 0;
    const v = c === 'x' ? r : (r & 0x3 | 0x8);
    return v.toString(16);
  });
}

function generatePageView() {
  const domain = randomElement(domains);
  const path = randomElement(paths);

  return {
    url: `https://${domain}${path}`,
    referrer: randomElement(referrers),
    userAgent: randomElement(userAgents),
    target: '',
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'page_view',
    name: '',
    clientId: CLIENT_ID,
  };
}

function generateCustomEvent() {
  const domain = randomElement(domains);

  return {
    url: `https://${domain}`,
    referrer: '',
    userAgent: randomElement(userAgents),
    target: randomElement(['#signup-btn', '#cta', '#download', '']),
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'custom',
    name: randomElement(eventNames),
    clientId: CLIENT_ID,
  };
}

function generateIncrementalReplayEvent() {
  const domain = randomElement(domains);

  // Target compressed size: ~3 KiB (incremental updates only)
  const targetCompressedSize = 2.5 * 1024 + Math.floor(Math.random() * 1024); // 2.5-3.5 KiB
  const events = [];

  // Just incremental snapshots (no full snapshot)
  let compressed = zlib.gzipSync(Buffer.from(JSON.stringify({
    url: `https://${domain}`,
    referrer: '',
    userAgent: randomElement(userAgents),
    target: '',
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'replay',
    name: '',
    clientId: CLIENT_ID,
    events: events,
  })));

  while (compressed.length < targetCompressedSize) {
    events.push({
      type: 3, // IncrementalSnapshot
      data: {
        source: Math.floor(Math.random() * 5),
        positions: Array(10).fill(null).map(() => ({
          x: Math.floor(Math.random() * 1920),
          y: Math.floor(Math.random() * 1080),
          id: Math.floor(Math.random() * 1000),
          timeOffset: Math.floor(Math.random() * 1000),
        })),
      },
      timestamp: Date.now() + Math.floor(Math.random() * 5000),
    });

    compressed = zlib.gzipSync(Buffer.from(JSON.stringify({
      url: `https://${domain}`,
      referrer: '',
      userAgent: randomElement(userAgents),
      target: '',
      sessionId: uuidv4(),
      timestamp: new Date().toISOString(),
      distinctId: uuidv4(),
      type: 'replay',
      name: '',
      clientId: CLIENT_ID,
      events: events,
    })));
  }

  return {
    url: `https://${domain}`,
    referrer: '',
    userAgent: randomElement(userAgents),
    target: '',
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'replay',
    name: '',
    clientId: CLIENT_ID,
    events: events,
  };
}

function generateReplayEvent() {
  const domain = randomElement(domains);

  // Target compressed size: 15-60 KiB (initial session with full snapshot)
  const targetCompressedSize = 15 * 1024 + Math.floor(Math.random() * 45 * 1024); // 15-60 KiB
  const events = [];

  // Add a full snapshot event (these are large)
  events.push({
    type: 2, // FullSnapshot
    data: {
      node: {
        type: 0,
        childNodes: Array(100).fill(null).map(() => ({
          type: 1,
          name: 'div',
          attributes: { class: 'container-' + Math.random().toString(36) },
          childNodes: Array(10).fill(null).map(() => ({
            type: 3,
            textContent: 'Lorem ipsum dolor sit amet consectetur adipiscing elit ' + Math.random().toString(36),
          })),
        })),
      },
      initialOffset: { top: 0, left: 0 },
    },
    timestamp: Date.now(),
  });

  // Keep adding events until we reach target COMPRESSED size
  let compressed = zlib.gzipSync(Buffer.from(JSON.stringify({
    url: `https://${domain}`,
    referrer: '',
    userAgent: randomElement(userAgents),
    target: '',
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'replay',
    name: '',
    clientId: CLIENT_ID,
    events: events,
  })));

  while (compressed.length < targetCompressedSize) {
    // Add more snapshot events with varied data
    events.push({
      type: 3, // IncrementalSnapshot
      data: {
        source: Math.floor(Math.random() * 5),
        positions: Array(50).fill(null).map(() => ({
          x: Math.floor(Math.random() * 1920),
          y: Math.floor(Math.random() * 1080),
          id: Math.floor(Math.random() * 1000),
          timeOffset: Math.floor(Math.random() * 1000),
        })),
        texts: Array(10).fill(null).map(() => ({
          id: Math.floor(Math.random() * 1000),
          value: 'User input text ' + Math.random().toString(36).substring(2, 15),
        })),
      },
      timestamp: Date.now() + Math.floor(Math.random() * 5000),
    });

    compressed = zlib.gzipSync(Buffer.from(JSON.stringify({
      url: `https://${domain}`,
      referrer: '',
      userAgent: randomElement(userAgents),
      target: '',
      sessionId: uuidv4(),
      timestamp: new Date().toISOString(),
      distinctId: uuidv4(),
      type: 'replay',
      name: '',
      clientId: CLIENT_ID,
      events: events,
    })));
  }

  return {
    url: `https://${domain}`,
    referrer: '',
    userAgent: randomElement(userAgents),
    target: '',
    sessionId: uuidv4(),
    timestamp: new Date().toISOString(),
    distinctId: uuidv4(),
    type: 'replay',
    name: '',
    clientId: CLIENT_ID,
    events: events,
  };
}

// Generate realistic payload distribution
// 60% page views, 20% custom events, 20% replays
const payloads = [];

console.log('Generating 60 page view payloads...');
for (let i = 0; i < 60; i++) {
  const event = generatePageView();
  const json = JSON.stringify(event);
  const compressed = zlib.gzipSync(Buffer.from(json));
  payloads.push(compressed.toString('base64'));
}

console.log('Generating 20 custom event payloads...');
for (let i = 0; i < 20; i++) {
  const event = generateCustomEvent();
  const json = JSON.stringify(event);
  const compressed = zlib.gzipSync(Buffer.from(json));
  payloads.push(compressed.toString('base64'));
}

console.log('Generating 5 initial session replay payloads (15-60 KiB compressed)...');
for (let i = 0; i < 5; i++) {
  const event = generateReplayEvent();
  const json = JSON.stringify(event);
  const uncompressedSize = json.length;
  const compressed = zlib.gzipSync(Buffer.from(json));
  const compressedSize = compressed.length;
  console.log(`  Initial replay ${i + 1}: ${(uncompressedSize / 1024).toFixed(1)} KiB → ${(compressedSize / 1024).toFixed(1)} KiB (${((compressedSize / uncompressedSize) * 100).toFixed(1)}% compression)`);
  payloads.push(compressed.toString('base64'));
}

console.log('Generating 15 incremental replay payloads (~3 KiB compressed)...');
for (let i = 0; i < 15; i++) {
  const event = generateIncrementalReplayEvent();
  const json = JSON.stringify(event);
  const uncompressedSize = json.length;
  const compressed = zlib.gzipSync(Buffer.from(json));
  const compressedSize = compressed.length;
  console.log(`  Incremental replay ${i + 1}: ${(uncompressedSize / 1024).toFixed(1)} KiB → ${(compressedSize / 1024).toFixed(1)} KiB (${((compressedSize / uncompressedSize) * 100).toFixed(1)}% compression)`);
  payloads.push(compressed.toString('base64'));
}

// Write to file
fs.writeFileSync('payloads.json', JSON.stringify(payloads, null, 2));
console.log(`Generated ${payloads.length} pre-compressed payloads`);
