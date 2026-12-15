# tigr_p256

NIST P-256 (secp256r1) for Tigr: ECDH key agreement and ECDSA signatures, with SEC1 point and DER signature encoding. Verified targets: Windows x64 and Linux x64.

## Install

```sh
daomai install tigr_p256
```

It depends on `tigr_sha256` and `tigr_hmac`.

## Quick start

```tigr
from p256 import public_key, ecdsa_sign_hash, ecdsa_verify

def main() -> None:
    priv: list[int] = [7] * 32        # demo key only; use a random secret key
    digest: list[int] = [1] * 32      # the hash of your message
    pub = public_key(priv)
    sig = ecdsa_sign_hash(priv, digest, "sha256")
    print(ecdsa_verify(pub, digest, sig))    # True

main()
```

Keys, digests and signatures are `list[int]` of bytes (0 to 255). The module has no secure random source: private keys must come from a cryptographically secure generator elsewhere. Read [Security](p256/docs/security.md) before using it with real keys.

## Imports

| Import | Gives | Page |
|---|---|---|
| `p256` | public keys and ECDH | [Keys and ECDH](p256/docs/keys-and-ecdh.md) |
| `p256` | ECDSA signing, verification, DER | [Signatures](p256/docs/signatures.md) |

Full index: [p256/docs/README.md](p256/docs/README.md). Licence: [MIT](p256/LICENSE-MIT) or [Apache-2.0](p256/LICENSE-APACHE).
