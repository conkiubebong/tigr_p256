# Security

## Constant time

The arithmetic and scalar multiplication used by key generation, ECDH and signing do not branch or index tables on the secret scalar or nonce: carries run through every limb, selections are masks, and scalar multiplication does the same steps for all 256 bits. The exponent loop of inversion branches on the public exponent.

One exception: the range check of a private key or nonce (`1 .. n-1`), done before it is used, compares limb by limb and stops at the first difference, so its running time depends on the value.

`ecdsa_verify` and point decoding work on public data and may branch.

Nothing is claimed about generated machine code or hardware timing; neither has been measured.

## Randomness

The module has no secure random source. Private keys must come from a cryptographically secure generator. Deterministic signing (RFC 6979) needs no nonce randomness.

## Review

The module is tested against published and differential vectors (see [Testing](testing.md)). Nothing in the repository records an independent security audit.
