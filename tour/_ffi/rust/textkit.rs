use std::slice;

#[no_mangle]
pub extern "C" fn textkit_words(text: *const u8, length: usize) -> usize {
    let bytes = unsafe { slice::from_raw_parts(text, length) };
    let mut words = 0;
    let mut inside = false;
    for &b in bytes {
        let space = b == b' ' || b == b'\n' || b == b'\t';
        if !space && !inside {
            words += 1;
        }
        inside = !space;
    }
    words
}

#[no_mangle]
pub extern "C" fn textkit_checksum(data: *const u8, length: usize) -> u32 {
    let bytes = unsafe { slice::from_raw_parts(data, length) };
    let mut a: u32 = 1;
    let mut b: u32 = 0;
    for &x in bytes {
        a = (a + x as u32) % 65521;
        b = (b + a) % 65521;
    }
    (b << 16) | a
}

#[no_mangle]
pub extern "C" fn textkit_upper(buffer: *mut u8, length: usize) {
    let bytes = unsafe { slice::from_raw_parts_mut(buffer, length) };
    bytes.make_ascii_uppercase();
}

#[no_mangle]
pub extern "C" fn textkit_reverse(buffer: *mut u8, length: usize) -> i32 {
    if buffer.is_null() {
        return -1;
    }
    let bytes = unsafe { slice::from_raw_parts_mut(buffer, length) };
    bytes.reverse();
    0
}
