use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

#[derive(Debug, Serialize, Deserialize, Clone)]
pub struct Ride {
    pub driver_id: String,
    pub timestamp: DateTime<Utc>,
    pub amount: f64,
}
