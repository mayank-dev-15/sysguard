use serde::Serialize;

#[derive(Serialize)]
pub struct CPUInfo {
    pub usage_percent: f64,
    pub cores: usize,
}

#[derive(Serialize)]
pub struct MemoryInfo {
    pub total_gb: f64,
    pub used_gb: f64,
    pub percent: f64,
}

#[derive(Serialize)]
pub struct DiskInfo {
    pub mount: String,
    pub total_gb: f64,
    pub used_gb: f64,
    pub percent: f64,
}

#[derive(Serialize)]
pub struct NetworkInfo {
    pub rx_bytes: u64,
    pub tx_bytes: u64,
}

#[derive(Serialize)]
pub struct ProcessInfo {
    pub name: String,
    pub pid: u32,
    pub cpu: f32,
    pub memory_mb: f64,
}

#[derive(Serialize)]
pub struct MetricsSnapshot {
    pub hostname: String,
    pub timestamp: String,
    pub cpu: CPUInfo,
    pub memory: MemoryInfo,
    pub disks: Vec<DiskInfo>,
    pub network: NetworkInfo,
    pub processes: Vec<ProcessInfo>,
}
