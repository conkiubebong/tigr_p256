# tigr-p256

NIST P-256 (secp256r1) for Tigr: ECDH key agreement and ECDSA signatures, with SEC1 point and DER signature encoding.

## Capabilities

Install with `daomai install tigr-p256`. Import: `p256`. Dependencies: `tigr-sha256` (`sha2`, `subtle`), `tigr-hmac` (`hmac`, for RFC 6979). Verified targets: Windows x64 and Linux x64.

| Task | Public API |
| --- | --- |
| Public key from a private key | `public_key(priv)` (65 bytes `04 X Y`), `public_key_compressed(priv)` |
| Validate and normalise a peer's key | `parse_public_key(data)` (compressed or uncompressed; `ValueError` if not on the curve) |
| ECDH (X coordinate, as TLS uses it) | `ecdh(priv, peer_public)` |
| ECDSA sign, deterministic RFC 6979 | `ecdsa_sign(priv, digest)` (HMAC-SHA256), `ecdsa_sign_hash(priv, digest, "sha384")` |
| ECDSA verify | `ecdsa_verify(public, digest, sig)`, `ecdsa_verify_message(public, message, sig, hash_name)` |
| DER signatures | `sig_to_der(sig)`, `sig_from_der(der)` (empty list when malformed) |
| Key check | `is_valid_private_key(priv)` |

Private keys are 32-byte big-endian integers in `1 .. n-1`. Signatures are `r || s`, 64 bytes. The ECDSA input is the digest the caller computed (leftmost 256 bits are used when longer). Invalid private keys, points and nonces raise `ValueError`; `ecdsa_verify` never raises and returns `False`.

```tigr
from p256 import public_key, ecdsa_sign, ecdsa_verify

pub = public_key(priv)
sig = ecdsa_sign(priv, digest32)
print(ecdsa_verify(pub, digest32, sig))
```

The module has no secure random source: generate private keys from a CSPRNG elsewhere (rejection sampling to `1 .. n-1`). Signing is deterministic (RFC 6979), so it needs no nonce randomness.

## Design

- **Montgomery arithmetic, 9 limbs of 30 bits**, one class for both the field prime and the group order. Carries run through every limb and the final reduction is a mask select.
- **Complete projective formulas** (Renes, Costello, Batina 2015, algorithms 4 and 6 for a = -3): no exceptional cases, so no branch on whether points are equal or at infinity.
- **Scalar multiplication** is double-and-add-always over all 256 bits with a mask select of the result. The fixed-window method would be about 30 percent faster; it was not done.
- **Deterministic ECDSA** like RustCrypto `p256`; Go's `crypto/ecdsa` is randomized, which the tests account for by only verifying its signatures.
- Verification handles public data and uses the same code.

## Constant time

Signing, key generation and ECDH run the same operations whatever the secret scalar or nonce is: no branch or table index depends on it; `ecdsa_verify` and point decoding operate on public data and may branch. The exponent loop of inversion branches on the public exponent. Not claimed: anything about generated machine code or hardware timing (not measured).

## Performance

Native release build, DaoMai 0.2.4, Windows x64 (`benchmarks/bench_p256.tg`): public key about 44 ms, ECDH about 40 ms, ECDSA sign about 41 ms, ECDSA verify about 79 ms.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

with `tigr-sha256` and `tigr-hmac` checked out beside this repository. `tests/test_p256.tg`: 230 checks, all pass on Windows x64 and as a native Linux x64 binary under WSL Debian. RFC 6979 appendix A.2.5 (key, nonce-derived signature), DER round trips and malformed DER, invalid keys, points, lengths, tampered signatures, and 213 differential vectors: public keys, ECDH, and verification of valid and corrupted Go signatures (from Go `crypto/ecdh` and `crypto/ecdsa`, re-checked by RustCrypto `p256` 0.13), plus 60 deterministic signatures made by RustCrypto that must match byte for byte. Generators: `tests/generators/`.

## Origin

Implemented from FIPS 186-5, SEC 1, RFC 6979 and the RCB 2015 paper. Behavior compared with Go (BSD-3-Clause) and RustCrypto `p256` (MIT or Apache-2.0); no code was copied.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)
