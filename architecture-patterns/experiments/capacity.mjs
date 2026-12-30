// Discrete-event model. All times are hypothetical milliseconds.
import assert from 'node:assert/strict';

function simulate(slots, resumeMs, burst) {
  const available = Array(slots).fill(0);
  const latencies = [];
  const workMs = 180;
  const deadlineMs = 500;
  const cycles = 100;
  const periodMs = 2000;
  const sessions = 24;
  let rejected = 0;
  for (let cycle = 0; cycle < cycles; cycle++) {
    for (let i = 0; i < sessions; i++) {
      const arrival = cycle * periodMs + (burst ? 0 : i * 75);
      const slot = available.indexOf(Math.min(...available));
      const completion = Math.max(arrival, available[slot]) + resumeMs + workMs;
      if (completion - arrival > deadlineMs) {
        rejected++;
        continue;
      }
      available[slot] = completion;
      latencies.push(completion - arrival);
    }
  }
  assert.equal(latencies.length + rejected, cycles * sessions);
  latencies.sort((a, b) => a - b);
  const seconds = slots * cycles * periodMs / 1000;
  return { slots, resumeMs, burst, accepted: latencies.length, rejected,
    p95Ms: latencies[Math.ceil(latencies.length * .95) - 1],
    slotSecondsPerCompletion: +(seconds / latencies.length).toFixed(3) };
}

const results = [false, true].flatMap(burst =>
  [simulate(24, 0, burst), simulate(12, 40, burst), simulate(4, 40, burst)]);
assert.deepEqual(results.map(r => r.rejected), [0, 0, 0, 0, 0, 1600]);
assert.deepEqual(results.map(r => r.p95Ms), [180, 220, 220, 180, 440, 440]);
console.log(JSON.stringify(results, null, 2));
