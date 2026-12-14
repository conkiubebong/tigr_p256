# Testing

Check out `tigr-sha256` and `tigr-hmac` beside this repository, then run:

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

`tests/test_p256.tg` has 230 checks:

- RFC 6979 appendix A.2.5 (public key, nonce, signature).
- DER round trips and malformed DER.
- Invalid keys, points and lengths, and tampered signatures.
- 213 differential vectors: public keys, ECDH, and verification of valid and corrupted Go signatures (from Go `crypto/ecdh` and `crypto/ecdsa`, re-checked by RustCrypto `p256` 0.13), plus 60 deterministic signatures made by RustCrypto that must match byte for byte.

The vector generators are in `tests/generators/` in the repository.

## Benchmark

`tests/benchmarks/bench_p256.tg` times public key generation, ECDH, signing and verification:

```sh
daomai build tests/benchmarks/bench_p256.tg --path . --path ../tigr-sha256 --path ../tigr-hmac --release -o bench.exe
```
