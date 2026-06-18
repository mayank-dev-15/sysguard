use crate::types::MetricsSnapshot;

pub struct Reporter {
    api_url: String,
    client: ureq::Agent,
}

impl Reporter {
    pub fn new(api_url: String) -> Self {
        let client = ureq::agent();
        Self { api_url, client }
    }

    pub fn send(&self, metrics: &MetricsSnapshot) -> Result<(), String> {
        let body = serde_json::to_vec(metrics).map_err(|e| format!("serialize: {}", e))?;
        let response = self
            .client
            .post(&format!("{}/api/metrics", self.api_url))
            .set("Content-Type", "application/json")
            .send_bytes(&body)
            .map_err(|e| format!("request: {}", e))?;

        if response.status() != 200 {
            return Err(format!("status: {}", response.status()));
        }
        Ok(())
    }
}
