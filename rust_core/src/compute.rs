use chrono::{Datelike, Duration, Utc};
use crate::ingest::RIDES;
use crate::models::Ride;

pub fn calculate_balance(driver_id: &str, period: &str) -> String {
    let rides = RIDES.lock().unwrap();
    let now = Utc::now();
    let filtered: Vec<&Ride> = rides.iter()
        .filter(|r| r.driver_id == driver_id && match period {
            "daily" => r.timestamp.date_naive() == now.date_naive(),
            "weekly" => {
                let start = now - Duration::days(7);
                r.timestamp >= start
            },
            "monthly" => r.timestamp.month() == now.month() && r.timestamp.year() == now.year(),
            _ => false
        })
        .collect();

    let gross_total: f64 = filtered.iter().map(|r| r.amount).sum();

    let commission = gross_total * 0.15;
    let tva = gross_total * 0.20;
    let urssaf = gross_total * 0.20;

    let net = gross_total - commission - tva - urssaf;
    format!("{:.2}", net)
}
