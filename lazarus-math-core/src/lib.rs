pub mod zk_stark;
pub use zk_stark::{generate_zk_shard_proof, verify_zk_shard_proof, ZKShardProof, ZKRecursiveProof, aggregate_zk_proofs, verify_recursive_proof};

use std::ffi::{CStr, CString};
use std::os::raw::{c_char, c_int};
use std::slice;

/// LazarusTensor represents a tensor using Q32.32 fixed-point arithmetic (i64)
/// ensuring 100% determinism across heterogeneous hardware (x86_64 AVX-512 vs ARM64 NEON).
#[repr(C)]
pub struct LazarusTensor {
    data: Vec<i64>,
    shape: Vec<usize>,
}

const SCALE: i64 = 1i64 << 32;

impl LazarusTensor {
    pub fn new(data: &[i64], shape: &[usize]) -> Self {
        LazarusTensor {
            data: data.to_vec(),
            shape: shape.to_vec(),
        }
    }

    /// Deterministic normalization (Q32.32 fixed-point)
    pub fn normalize(&mut self) {
        if self.data.is_empty() {
            return;
        }
        // Find max for numerical stability in fixed-point
        let mut max_val = self.data[0];
        for &val in &self.data {
            if val > max_val {
                max_val = val;
            }
        }

        // Subtract max and apply deterministic truncation & exp/softmax approximation
        let mut sum_exp: i128 = 0;
        let mut exp_vals = Vec::with_capacity(self.data.len());
        
        for &val in &self.data {
            let diff = val - max_val;
            let fixed_exp = approx_exp_q32_32(diff);
            sum_exp += fixed_exp as i128;
            exp_vals.push(fixed_exp);
        }

        if sum_exp == 0 {
            sum_exp = SCALE as i128;
        }

        for (i, &ev) in exp_vals.iter().enumerate() {
            let scaled = ((ev as i128) * (SCALE as i128)) / sum_exp;
            // Truncate mantisa mask (deterministic bitmask for floating point truncation)
            let truncated = (scaled as i64) & !0xFF;
            self.data[i] = truncated;
        }
    }

    pub fn dot(&self, other: &LazarusTensor) -> i64 {
        let mut acc: i128 = 0;
        let limit = std::cmp::min(self.data.len(), other.data.len());
        for i in 0..limit {
            let prod = ((self.data[i] as i128) * (other.data[i] as i128)) >> 32;
            acc += prod;
        }
        (acc as i64) & !0xFF
    }
}

fn approx_exp_q32_32(x: i64) -> i64 {
    if x < -(32i64 << 32) {
        return 0;
    }
    if x >= 0 {
        return SCALE;
    }
    let x_i128 = x as i128;
    let x2 = (x_i128 * x_i128) >> 32;
    let x2_div_2 = x2 / 2;
    
    let res = (SCALE as i128) + x_i128 + x2_div_2;
    if res < 0 {
        0
    } else if res > (SCALE as i128) {
        SCALE
    } else {
        res as i64
    }
}

// C-ABI Exports

#[no_mangle]
pub extern "C" fn lazarus_tensor_new(data: *const i64, len: usize) -> *mut LazarusTensor {
    if data.is_null() || len == 0 {
        return std::ptr::null_mut();
    }
    let slice = unsafe { slice::from_raw_parts(data, len) };
    let tensor = LazarusTensor::new(slice, &[len]);
    Box::into_raw(Box::new(tensor))
}

#[no_mangle]
pub extern "C" fn lazarus_tensor_free(tensor: *mut LazarusTensor) {
    if !tensor.is_null() {
        unsafe {
            let _ = Box::from_raw(tensor);
        }
    }
}

#[no_mangle]
pub extern "C" fn lazarus_tensor_normalize(tensor: *mut LazarusTensor) {
    if !tensor.is_null() {
        unsafe {
            (*tensor).normalize();
        }
    }
}

#[no_mangle]
pub extern "C" fn lazarus_tensor_dot(a: *const LazarusTensor, b: *const LazarusTensor) -> i64 {
    if a.is_null() || b.is_null() {
        return 0;
    }
    unsafe {
        (*a).dot(&*b)
    }
}

#[no_mangle]
pub extern "C" fn lazarus_tensor_get(tensor: *const LazarusTensor, index: usize, out: *mut i64) -> c_int {
    if tensor.is_null() || out.is_null() {
        return -1;
    }
    unsafe {
        let data_slice = (*tensor).data.as_slice();
        if index < data_slice.len() {
            *out = data_slice[index];
            0
        } else {
            -1
        }
    }
}

/// Verifies whether a reported tensor output matches the deterministic execution
/// of Q32.32 normalization over the input tensor.
/// Returns:
///   1 -> Discrepancy detected (Fraud proven)
///   0 -> Output is completely deterministic and honest (No fraud)
///  -1 -> Invalid inputs or null pointers
#[no_mangle]
pub extern "C" fn lazarus_verify_fraud_proof(
    reported_data: *const i64,
    reported_len: usize,
    input_data: *const i64,
    input_len: usize,
) -> c_int {
    if reported_data.is_null() || input_data.is_null() || reported_len == 0 || input_len == 0 {
        return -1;
    }
    if reported_len != input_len {
        return 1; // Length mismatch is immediate evidence of fraud
    }

    let reported_slice = unsafe { slice::from_raw_parts(reported_data, reported_len) };
    let input_slice = unsafe { slice::from_raw_parts(input_data, input_len) };

    let mut tensor = LazarusTensor::new(input_slice, &[input_len]);
    tensor.normalize();

    for i in 0..input_len {
        if tensor.data[i] != reported_slice[i] {
            return 1; // Discrepancy found: Fraud proven!
        }
    }

    0 // Honest execution
}

/// Verifies an inference commitment dot-product against a claimed output.
/// Returns:
///   1 -> Discrepancy detected (Fraud proven)
///   0 -> Honest output matches zk-STARK / deterministic trace
///  -1 -> Invalid inputs
#[no_mangle]
pub extern "C" fn lazarus_verify_stark_discrepancy(
    claimed_output: i64,
    a_data: *const i64,
    b_data: *const i64,
    len: usize,
) -> c_int {
    if a_data.is_null() || b_data.is_null() || len == 0 {
        return -1;
    }
    let slice_a = unsafe { slice::from_raw_parts(a_data, len) };
    let slice_b = unsafe { slice::from_raw_parts(b_data, len) };

    let t1 = LazarusTensor::new(slice_a, &[len]);
    let t2 = LazarusTensor::new(slice_b, &[len]);

    let expected = t1.dot(&t2);
    if claimed_output != expected {
        1 // Fraud proven: discrepancy between claimed output and deterministic execution
    } else {
        0 // Valid
    }
}

/// Generates a succinct zk-STARK / Plonky3 shard proof and returns it as a JSON C-string.
/// Returns 0 on success, -1 on failure.
#[no_mangle]
pub extern "C" fn lazarus_zk_generate_shard_proof(
    shard_id: u64,
    initial_state: i64,
    steps: u32,
    inputs: *const i64,
    inputs_len: usize,
    out_proof_json: *mut *mut c_char,
) -> c_int {
    if out_proof_json.is_null() || steps == 0 {
        return -1;
    }
    let input_slice = if !inputs.is_null() && inputs_len > 0 {
        unsafe { slice::from_raw_parts(inputs, inputs_len) }
    } else {
        &[]
    };

    match generate_zk_shard_proof(shard_id, initial_state, steps, input_slice) {
        Ok(proof) => match serde_json::to_string(&proof) {
            Ok(json_str) => match CString::new(json_str) {
                Ok(c_str) => {
                    unsafe {
                        *out_proof_json = c_str.into_raw();
                    }
                    0
                }
                Err(_) => -1,
            },
            Err(_) => -1,
        },
        Err(_) => -1,
    }
}

/// Verifies a serialized zk-STARK shard proof (JSON C-string).
/// Returns:
///   1 -> Valid proof (Verified successfully)
///   0 -> Invalid / tampered proof (Rejected)
///  -1 -> Parse error or null pointer
#[no_mangle]
pub extern "C" fn lazarus_zk_verify_shard_proof(proof_json: *const c_char) -> c_int {
    if proof_json.is_null() {
        return -1;
    }
    let c_str = unsafe { CStr::from_ptr(proof_json) };
    let json_str = match c_str.to_str() {
        Ok(s) => s,
        Err(_) => return -1,
    };

    let proof: ZKShardProof = match serde_json::from_str(json_str) {
        Ok(p) => p,
        Err(_) => return -1,
    };

    match verify_zk_shard_proof(&proof) {
        Ok(true) => 1,
        Ok(false) => 0,
        Err(_) => -1,
    }
}

/// Frees a C-string allocated by Rust (such as the JSON output of proof generation).
#[no_mangle]
pub extern "C" fn lazarus_zk_free_string(ptr: *mut c_char) {
    if !ptr.is_null() {
        unsafe {
            let _ = CString::from_raw(ptr);
        }
    }
}

/// Aggregates multiple zk-STARK proofs into a single JSON C-string.
#[no_mangle]
pub extern "C" fn lazarus_zk_aggregate_proofs(
    proofs_json_array: *const c_char,
    out_rec_proof_json: *mut *mut c_char,
) -> c_int {
    if proofs_json_array.is_null() || out_rec_proof_json.is_null() {
        return -1;
    }
    let c_str = unsafe { CStr::from_ptr(proofs_json_array) };
    let json_str = match c_str.to_str() {
        Ok(s) => s,
        Err(_) => return -1,
    };
    
    let proofs: Vec<ZKShardProof> = match serde_json::from_str(json_str) {
        Ok(p) => p,
        Err(_) => return -1,
    };
    
    match aggregate_zk_proofs(&proofs) {
        Ok(rec_proof) => match serde_json::to_string(&rec_proof) {
            Ok(out_str) => match CString::new(out_str) {
                Ok(c_out) => unsafe {
                    *out_rec_proof_json = c_out.into_raw();
                    0
                },
                Err(_) => -1,
            },
            Err(_) => -1,
        },
        Err(_) => -1,
    }
}

/// Verifies a recursive zk-STARK proof (JSON C-string).
#[no_mangle]
pub extern "C" fn lazarus_zk_verify_recursive_proof(rec_proof_json: *const c_char) -> c_int {
    if rec_proof_json.is_null() {
        return -1;
    }
    let c_str = unsafe { CStr::from_ptr(rec_proof_json) };
    let json_str = match c_str.to_str() {
        Ok(s) => s,
        Err(_) => return -1,
    };
    
    let rec_proof: ZKRecursiveProof = match serde_json::from_str(json_str) {
        Ok(p) => p,
        Err(_) => return -1,
    };
    
    match verify_recursive_proof(&rec_proof) {
        Ok(true) => 1,
        Ok(false) => 0,
        Err(_) => -1,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_tensor_determinism() {
        let data = vec![1i64 << 32, 2i64 << 32, 3i64 << 32];
        let mut t1 = LazarusTensor::new(&data, &[3]);
        let mut t2 = LazarusTensor::new(&data, &[3]);

        t1.normalize();
        t2.normalize();

        assert_eq!(t1.data, t2.data, "Tensor normalization must be strictly deterministic");
    }

    #[test]
    fn test_tensor_dot() {
        let d1 = vec![1i64 << 32];
        let d2 = vec![2i64 << 32];
        let t1 = LazarusTensor::new(&d1, &[1]);
        let t2 = LazarusTensor::new(&d2, &[1]);
        let dot = t1.dot(&t2);
        assert_eq!(dot & !0xFF, (2i64 << 32) & !0xFF);
    }

    #[test]
    fn test_fraud_proof_verification() {
        let input = vec![1i64 << 32, 2i64 << 32, 3i64 << 32];
        let mut expected = LazarusTensor::new(&input, &[3]);
        expected.normalize();

        // 1. Honest validator: reported output matches expected
        let honest_res = lazarus_verify_fraud_proof(
            expected.data.as_ptr(),
            expected.data.len(),
            input.as_ptr(),
            input.len(),
        );
        assert_eq!(honest_res, 0, "Honest execution must return 0 (no fraud)");

        // 2. Fraudulent validator: tampered output
        let mut tampered = expected.data.clone();
        tampered[0] += 1000;
        let fraud_res = lazarus_verify_fraud_proof(
            tampered.as_ptr(),
            tampered.len(),
            input.as_ptr(),
            input.len(),
        );
        assert_eq!(fraud_res, 1, "Tampered output must be caught as fraud (return 1)");
    }

    #[test]
    fn test_stark_discrepancy_verification() {
        let d1 = vec![1i64 << 32];
        let d2 = vec![2i64 << 32];
        let honest_dot = (2i64 << 32) & !0xFF;

        let res_honest = lazarus_verify_stark_discrepancy(honest_dot, d1.as_ptr(), d2.as_ptr(), 1);
        assert_eq!(res_honest, 0, "Honest dot product should match");

        let fraudulent_dot = honest_dot + 9999;
        let res_fraud = lazarus_verify_stark_discrepancy(fraudulent_dot, d1.as_ptr(), d2.as_ptr(), 1);
        assert_eq!(res_fraud, 1, "Discrepancy must be flagged as fraud");
    }

    #[test]
    fn test_zk_stark_c_abi() {
        let inputs = vec![1i64 << 32, 2i64 << 32];
        let mut out_ptr: *mut c_char = std::ptr::null_mut();

        let ret = lazarus_zk_generate_shard_proof(
            10,
            5i64 << 32,
            8,
            inputs.as_ptr(),
            inputs.len(),
            &mut out_ptr,
        );
        assert_eq!(ret, 0, "C-ABI proof generation should succeed");
        assert!(!out_ptr.is_null());

        let verify_res = lazarus_zk_verify_shard_proof(out_ptr);
        assert_eq!(verify_res, 1, "C-ABI proof verification must return 1 for valid proof");

        lazarus_zk_free_string(out_ptr);
    }

    #[test]
    fn test_calculate_royalties_dynamic() {
        let mut creator = 0i64;
        let mut validator = 0i64;
        let mut treasury = 0i64;

        // Test 80% creator, 15% validator, 5% treasury for 1000 ulaz
        let ret = lazarus_calculate_royalties_dynamic(1000, 80, 15, 5, &mut creator, &mut validator, &mut treasury);
        assert_eq!(ret, 0);
        assert_eq!(creator, 800);
        assert_eq!(validator, 150);
        assert_eq!(treasury, 50);

        // Test with remainder: 1001 ulaz with 85/10/5
        let ret2 = lazarus_calculate_royalties_dynamic(1001, 85, 10, 5, &mut creator, &mut validator, &mut treasury);
        assert_eq!(ret2, 0);
        assert_eq!(creator + validator + treasury, 1001);
    }
}

#[no_mangle]
pub extern "C" fn lazarus_calculate_royalties_dynamic(
    total_fee: i64,
    creator_pct: i64,
    validator_pct: i64,
    treasury_pct: i64,
    creator_share: *mut i64,
    validator_share: *mut i64,
    treasury_share: *mut i64,
) -> c_int {
    if creator_share.is_null() || validator_share.is_null() || treasury_share.is_null() {
        return -1;
    }
    if creator_pct < 0 || validator_pct < 0 || treasury_pct < 0 {
        return -2;
    }
    if creator_pct + validator_pct + treasury_pct != 100 {
        return -3;
    }

    let creator = (total_fee as i128 * creator_pct as i128) / 100;
    let validator = (total_fee as i128 * validator_pct as i128) / 100;
    let treasury = (total_fee as i128 * treasury_pct as i128) / 100;

    let sum = creator + validator + treasury;
    let remainder = (total_fee as i128) - sum;

    unsafe {
        *creator_share = (creator + remainder) as i64; // Remainder goes to creator
        *validator_share = validator as i64;
        *treasury_share = treasury as i64;
    }
    0
}

#[no_mangle]
pub extern "C" fn lazarus_calculate_royalties(
    total_fee: i64,
    creator_share: *mut i64,
    validator_share: *mut i64,
    treasury_share: *mut i64,
) -> c_int {
    lazarus_calculate_royalties_dynamic(
        total_fee,
        85,
        10,
        5,
        creator_share,
        validator_share,
        treasury_share,
    )
}
