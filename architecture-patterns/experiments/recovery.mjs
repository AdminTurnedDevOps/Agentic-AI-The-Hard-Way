// Run only with temporary, synthetic data. The test process represents a worker.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const read = file => JSON.parse(readFileSync(file, 'utf8'));

function publish(file, value) {
  writeFileSync(file + '.tmp', JSON.stringify(value), { flush: true });
  renameSync(file + '.tmp', file);
}

// A single-writer ticket service with an optional idempotency key.
function createTicket(key) {
  const tickets = read('tickets.json');
  const prior = key && tickets.find(ticket => ticket.key === key);
  if (prior) return prior.id;
  const id = tickets.length + 1;
  publish('tickets.json', [...tickets, { id, key }]);
  return id;
}

function worker(mode, fault) {
  const state = read('turn.json');
  if (state.receipt) return;
  if (fault === 'before') process.exit(71);
  const receipt = createTicket(mode === 'keyed' ? state.operation : null);
  if (fault === 'after') process.exit(72);
  publish('turn.json', { ...state, receipt });
}

function runWorker(cwd, mode, fault, expected) {
  const result = spawnSync(process.execPath, [fileURLToPath(import.meta.url), 'worker', mode, fault],
    { cwd, encoding: 'utf8', timeout: 10000 });
  if (result.error) throw result.error;
  assert.equal(result.status, expected, result.stderr || String(result.signal));
}

function experiment(root, mode, fault) {
  const samples = [];
  for (let i = 0; i < 30; i++) {
    const operation = 'turn-' + i;
    publish(join(root, 'tickets.json'), []);
    publish(join(root, 'turn.json'), { operation });
    runWorker(root, mode, fault, fault === 'before' ? 71 : 72);
    const start = performance.now();
    runWorker(root, mode, 'none', 0);
    const turn = read(join(root, 'turn.json'));
    const elapsed = performance.now() - start;
    const tickets = read(join(root, 'tickets.json'));
    const expected = mode === 'unkeyed' && fault === 'after' ? 2 : 1;
    assert.equal(tickets.length, expected);
    assert.equal(turn.operation, operation);
    assert.equal(turn.receipt, expected);
    samples.push({ milliseconds: +elapsed.toFixed(3), tickets: tickets.length });
  }
  const sorted = samples.map(s => s.milliseconds).sort((a, b) => a - b);
  const percentile = p => sorted[Math.ceil(p * samples.length) - 1];
  return { mode, fault, duplicates: samples.filter(s => s.tickets > 1).length,
    p50: percentile(.50), p95: percentile(.95), samples };
}

if (process.argv[2] === 'worker') {
  worker(process.argv[3], process.argv[4]);
} else {
  const root = mkdtempSync(join(tmpdir(), 'guide-recovery-'));
  try {
    const results = [];
    for (const fault of ['before', 'after']) {
      for (const mode of ['unkeyed', 'keyed']) results.push(experiment(root, mode, fault));
    }
    console.log(JSON.stringify({ node: process.version, os: process.platform, arch: process.arch, results }, null, 2));
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}
