//! Benchmark runner for the Rust implementation.
//!
//! Usage: `bench_rust [SIZE] [ITERATIONS]`
//! Defaults: SIZE = 10_000_000, ITERATIONS = 3.

use std::time::Instant;

use bench_rust::{filter_parallel, filter_sequential, generate, DEFAULT_SIZE};

fn measure<F: Fn() -> usize>(iterations: usize, task: F) -> Vec<u128> {
    // Warm up once (not measured), mirroring the original benchmark.
    let _ = task();
    (0..iterations)
        .map(|_| {
            let start = Instant::now();
            let found = task();
            let elapsed = start.elapsed().as_millis();
            std::hint::black_box(found);
            elapsed
        })
        .collect()
}

fn report(name: &str, times: &[u128]) {
    if times.is_empty() {
        println!("{name}: no measurements");
        return;
    }
    let sum: u128 = times.iter().sum();
    let avg = sum / times.len() as u128;
    let max = times.iter().copied().max().unwrap_or(0);
    let min = times.iter().copied().min().unwrap_or(0);
    println!("{name}: {avg}ms (max: {max}ms, min: {min}ms)");
}

fn main() {
    let mut args = std::env::args().skip(1);
    let size: usize = args
        .next()
        .and_then(|s| s.parse().ok())
        .unwrap_or(DEFAULT_SIZE);
    let iterations: usize = args.next().and_then(|s| s.parse().ok()).unwrap_or(3);

    println!("Rust benchmark: size={size}, iterations={iterations}");
    let input = generate(size);

    let seq_times = measure(iterations, || filter_sequential(&input).len());
    report("sequential", &seq_times);

    let par_times = measure(iterations, || filter_parallel(&input).len());
    report("parallel", &par_times);

    let found = filter_sequential(&input).len();
    println!("{found} files found.");
}
