# Design

- **Montgomery arithmetic, 9 limbs of 30 bits**, one class for both the field prime and the group order. Carries run through every limb and the final reduction is a mask select.
- **Complete projective formulas** (Renes, Costello, Batina 2015, algorithms 4 and 6 for a = -3): no exceptional cases, so no branch on whether points are equal or at infinity.
- **Scalar multiplication** is double-and-add-always over all 256 bits with a mask select of the result. A fixed-window method would be faster (estimated at about 30 percent, not measured here); it is not implemented.
- **Deterministic ECDSA** like RustCrypto `p256`. Go's `crypto/ecdsa` is randomized, which the tests account for by only verifying its signatures.
- Verification handles public data and uses the same arithmetic.

## Origin

Implemented from FIPS 186-5, SEC 1, RFC 6979 and the RCB 2015 paper. Behavior was compared with Go (BSD-3-Clause) and RustCrypto `p256` (MIT or Apache-2.0); no code was copied.

The source files are listed in the [module map](../MODULE_MAP.md).
