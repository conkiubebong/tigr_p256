# tigr-p256 documentation

- [Keys and ECDH](keys-and-ecdh.md): private keys, public key encodings, shared secrets.
- [Signatures](signatures.md): ECDSA signing, verification, DER.
- [Troubleshooting](troubleshooting.md): errors and `False` results.
- [Security](security.md): what is constant time and what is not.
- [Design](design.md): arithmetic, point formulas, origin.
- [Platforms and performance](platforms.md)
- [Testing](testing.md): running the tests, vectors, benchmark.

Every byte string is a `list[int]` with values 0 to 255.

The [module map](../MODULE_MAP.md) lists each source file and what it owns.
