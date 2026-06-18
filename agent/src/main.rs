mod collector;
mod reporter;
mod types;

use std::env;
use std::thread;
use std::time::Duration;
use sysinfo::System;

fn main() {
    let args: Vec<String> = env::args().collect();

    let hostname = args
        .iter()
        .position(|a| a == "--hostname")
        .and_then(|i| args.get(i + 1))
        .cloned()
        .unwrap_or_else(|| {
            System::host_name().unwrap_or_else(|| "unknown".to_string())
        });

    let api_url = args
        .iter()
        .position(|a| a == "--api-url")
        .and_then(|i| args.get(i + 1))
        .cloned()
        .unwrap_or_else(|| "http://localhost:8080".to_string());

    let interval = args
        .iter()
        .position(|a| a == "--interval")
        .and_then(|i| args.get(i + 1))
        .and_then(|s| s.parse::<u64>().ok())
        .unwrap_or(5);

    eprintln!(
        "sysguard-agent starting: hostname={} api={} interval={}s",
        hostname, api_url, interval
    );

    let mut collector = collector::Collector::new(hostname);
    let reporter = reporter::Reporter::new(api_url);

    loop {
        let metrics = collector.collect();
        match reporter.send(&metrics) {
            Ok(()) => eprint!("."),
            Err(e) => eprintln!("\nerror: {}", e),
        }
        thread::sleep(Duration::from_secs(interval));
    }
}
