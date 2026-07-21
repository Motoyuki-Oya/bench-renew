/**
 * Benchmark runner for the TypeScript implementation.
 *
 * Usage: `npm start -- [SIZE] [ITERATIONS]`
 * Defaults: SIZE = 10_000_000, ITERATIONS = 3.
 */

import { DEFAULT_SIZE, filterSequential, generate } from "./bench.js";

function measure(iterations: number, task: () => number): number[] {
  // Warm up once (not measured), mirroring the original benchmark.
  task();
  const times: number[] = [];
  for (let i = 0; i < iterations; i++) {
    const start = performance.now();
    const found = task();
    void found;
    times.push(Math.round(performance.now() - start));
  }
  return times;
}

function report(name: string, times: number[]): void {
  if (times.length === 0) {
    console.log(`${name}: no measurements`);
    return;
  }
  const sum = times.reduce((a, b) => a + b, 0);
  const avg = Math.round(sum / times.length);
  const max = Math.max(...times);
  const min = Math.min(...times);
  console.log(`${name}: ${avg}ms (max: ${max}ms, min: ${min}ms)`);
}

function parseIntOr(value: string | undefined, fallback: number): number {
  if (value === undefined) return fallback;
  const parsed = Number.parseInt(value, 10);
  return Number.isNaN(parsed) ? fallback : parsed;
}

function main(): void {
  const size = parseIntOr(process.argv[2], DEFAULT_SIZE);
  const iterations = parseIntOr(process.argv[3], 3);

  console.log(`TypeScript benchmark: size=${size}, iterations=${iterations}`);
  const input = generate(size);

  const seqTimes = measure(iterations, () => filterSequential(input).length);
  report("sequential", seqTimes);

  console.log(`${filterSequential(input).length} files found.`);
}

main();
