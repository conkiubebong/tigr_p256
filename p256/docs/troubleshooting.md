# Troubleshooting

| Symptom | Cause |
|---|---|
| `ValueError: p256: invalid private key` | not 32 bytes, zero, or not below the group order. See [private keys](keys-and-ecdh.md#private-keys). |
| `ValueError: p256: invalid public key` | not a 65-byte `04 X Y` or 33-byte `02`/`03` encoding, a coordinate out of range, or a point that is not on the curve. |
| `ValueError: p256: invalid nonce` | the nonce given to `ecdsa_sign_with_nonce` is not in `1 .. n-1`. |
| `ValueError: p256: signature must be 64 bytes` | `sig_to_der` was given something other than `r \|\| s`. |
| `sig_from_der` returns `[]` | the DER input is malformed. |
| `ecdsa_verify` returns `False` for a signature from another library | check that it is in the 64-byte form (convert DER with `sig_from_der`) and that you pass the digest, not the message. |
| Running with `daomai run` is very slow | build natively: `daomai build --release`. The test runner does this. |
