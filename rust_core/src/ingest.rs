use std::fs::File;
use std::io::{BufReader, Read};
use std::sync::Mutex;
use lazy_static::lazy_static;
use crate::models::Ride;

lazy_static! {
    pub static ref RIDES: Mutex<Vec<Ride>> = Mutex::new(Vec::new());
}

pub fn load_file(path: &str) {
    let file = File::open(path).expect("cannot open file");
    let mut reader = BufReader::new(file);
    let mut content = String::new();

    reader.read_to_string(&mut content).unwrap();
    let parsed: Vec<Ride> = if path.ends_with(".json") {
        serde_json::from_str(&content).expect("invalid JSON format")
    } else if path.ends_with(".csv") {
        let mut rdr = csv::Reader::from_reader(content.as_bytes());
        let mut result = Vec::new();

        for rec in rdr.deserialize::<Ride>() {
            match rec {
                Ok(ride) => result.push(ride),
                Err(e) => {
                    println!("Erreur de parsing CSV: {}", e);
                }
            }
        }

        result
    } else {
        panic!("unsupported file format");
    };

    let mut data = RIDES.lock().unwrap();
    data.extend(parsed);
}
