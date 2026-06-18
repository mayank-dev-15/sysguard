use sysinfo::{
    CpuRefreshKind, Disks, MemoryRefreshKind, Networks, ProcessesToUpdate, System,
};
use crate::types::{CPUInfo, DiskInfo, MemoryInfo, MetricsSnapshot, NetworkInfo, ProcessInfo};

pub struct Collector {
    sys: System,
    hostname: String,
}

impl Collector {
    pub fn new(hostname: String) -> Self {
        let mut sys = System::new();
        sys.refresh_cpu_specifics(CpuRefreshKind::everything());
        sys.refresh_memory_specifics(MemoryRefreshKind::everything());
        sys.refresh_disks_list();
        sys.refresh_networks_list();
        Self { sys, hostname }
    }

    pub fn collect(&mut self) -> MetricsSnapshot {
        self.sys.refresh_cpu_specifics(CpuRefreshKind::everything());
        self.sys.refresh_memory_specifics(MemoryRefreshKind::everything());
        self.sys.refresh_disks_list();
        self.sys.refresh_networks_list();
        self.sys.refresh_processes(ProcessesToUpdate::All, true);

        let cpu = CPUInfo {
            usage_percent: (self.sys.global_cpu_usage() * 100.0).round() / 100.0,
            cores: self.sys.cpus().len(),
        };

        let total_gb = self.sys.total_memory() as f64 / (1024.0 * 1024.0 * 1024.0);
        let used_gb = self.sys.used_memory() as f64 / (1024.0 * 1024.0 * 1024.0);
        let mem_pct = if total_gb > 0.0 {
            (used_gb / total_gb * 100.0 * 100.0).round() / 100.0
        } else {
            0.0
        };
        let mem = MemoryInfo {
            total_gb: (total_gb * 100.0).round() / 100.0,
            used_gb: (used_gb * 100.0).round() / 100.0,
            percent: mem_pct,
        };

        let disks: Vec<DiskInfo> = Disks::new_with_refreshed_list()
            .iter()
            .map(|d| {
                let total = d.total_space() as f64 / (1024.0 * 1024.0 * 1024.0);
                let used =
                    (d.total_space() - d.available_space()) as f64 / (1024.0 * 1024.0 * 1024.0);
                let pct = if total > 0.0 {
                    (used / total * 100.0 * 100.0).round() / 100.0
                } else {
                    0.0
                };
                DiskInfo {
                    mount: d.mount_point().to_string_lossy().to_string(),
                    total_gb: (total * 100.0).round() / 100.0,
                    used_gb: (used * 100.0).round() / 100.0,
                    percent: pct,
                }
            })
            .collect();

        let net = Networks::new_with_refreshed_list();
        let (mut rx, mut tx) = (0u64, 0u64);
        for (_, n) in &net {
            rx += n.total_received();
            tx += n.total_transmitted();
        }
        let network = NetworkInfo {
            rx_bytes: rx,
            tx_bytes: tx,
        };

        let processes: Vec<ProcessInfo> = self
            .sys
            .processes()
            .iter()
            .map(|(pid, p)| {
                let mem_mb = p.memory() as f64 / (1024.0 * 1024.0);
                ProcessInfo {
                    name: p.name().to_string_lossy().to_string(),
                    pid: pid.as_u32(),
                    cpu: (p.cpu_usage() * 100.0).round() / 100.0,
                    memory_mb: (mem_mb * 100.0).round() / 100.0,
                }
            })
            .collect();

        MetricsSnapshot {
            hostname: self.hostname.clone(),
            timestamp: iso_timestamp(),
            cpu,
            memory: mem,
            disks,
            network,
            processes,
        }
    }
}

fn iso_timestamp() -> String {
    let dur = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap_or_default();
    let secs = dur.as_secs();

    let days = secs / 86400;
    let tod = secs % 86400;
    let h = tod / 3600;
    let m = (tod % 3600) / 60;
    let s = tod % 60;

    let (y, mo, d) = days_to_ymd(days);
    format!("{:04}-{:02}-{:02}T{:02}:{:02}:{:02}Z", y, mo, d, h, m, s)
}

fn days_to_ymd(mut days: u64) -> (u64, u64, u64) {
    let mut y = 1970u64;
    loop {
        let yd = if is_leap(y) { 366 } else { 365 };
        if days < yd {
            break;
        }
        days -= yd;
        y += 1;
    }
    let mdays: [u64; 12] = if is_leap(y) {
        [31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]
    } else {
        [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]
    };
    let mut mo = 1u64;
    for &md in &mdays {
        if days < md {
            break;
        }
        days -= md;
        mo += 1;
    }
    (y, mo, days + 1)
}

fn is_leap(y: u64) -> bool {
    (y % 4 == 0 && y % 100 != 0) || y % 400 == 0
}
