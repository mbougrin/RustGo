mod ingest;
mod compute;
mod models;

use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use crate::ingest::RIDES;

#[unsafe(no_mangle)]
pub extern "C" fn get_rides_json() -> *mut std::os::raw::c_char {
    use std::ffi::CString;
    let rides = RIDES.lock().unwrap();

    let json = serde_json::to_string(&*rides).unwrap_or("[]".to_string());

    CString::new(json).unwrap().into_raw()
}

#[unsafe(no_mangle)]
pub extern "C" fn ingest_data(path: *const c_char) {
    let c_str = unsafe { CStr::from_ptr(path) };
    let filename = c_str.to_str().unwrap();
    ingest::load_file(filename);
}

#[unsafe(no_mangle)]
pub extern "C" fn compute_balance(driver_id: *const c_char, period: *const c_char) -> *const c_char {
    let id = unsafe { CStr::from_ptr(driver_id) }.to_str().unwrap();
    let p = unsafe { CStr::from_ptr(period) }.to_str().unwrap();

    let balance = compute::calculate_balance(id, p);
    CString::new(balance).unwrap().into_raw()
}
