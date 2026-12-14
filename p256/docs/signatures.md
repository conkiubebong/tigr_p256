# Signatures

A signature is `r || s`, 64 bytes. Signing and verification take the digest of the message, which you compute. Any length is accepted: the leftmost 256 bits of a longer digest are used, and a shorter one is padded with zeros on the left.

## Signing

| Function | Nonce |
|---|---|
| `ecdsa_sign(priv, digest)` | deterministic, RFC 6979 with HMAC-SHA256 |
| `ecdsa_sign_hash(priv, digest, hash_name)` | deterministic, RFC 6979 with HMAC over `hash_name`, such as `"sha256"`, `"sha384"` or `"sha512"` |
| `ecdsa_sign_with_nonce(priv, digest, nonce)` | chosen by you |

Signing is deterministic, so it needs no randomness: the same key, digest and hash name give the same signature.

Prefer the first two. A nonce passed to `ecdsa_sign_with_nonce` must be secret, unique and unbiased, or the private key can be recovered from signatures. It must be a 32-byte value in `1 .. n-1`.

An invalid private key or nonce raises `ValueError`, as does a nonce that would give `r = 0` or `s = 0`.

## Verifying

| Function | Input |
|---|---|
| `ecdsa_verify(public, digest, sig)` | a digest |
| `ecdsa_verify_message(public, message, sig, hash_name)` | the message; it is hashed with `hash_name` first |

`public` may be compressed or uncompressed. `ecdsa_verify` returns `False` for a wrong signature length, `r` or `s` outside `1 .. n-1`, an invalid public key or a signature that does not match. `ecdsa_verify_message` raises `ValueError` for an unknown hash name.

```tigr
from p256 import public_key, ecdsa_sign_hash, ecdsa_verify, ecdsa_verify_message
from sha2 import sha384

def main() -> None:
    priv: list[int] = [7] * 32        # demo key only
    message: list[int] = [97, 98, 99]
    pub = public_key(priv)

    sig = ecdsa_sign_hash(priv, sha384(message), "sha384")
    print(len(sig))                                              # 64
    print(ecdsa_verify(pub, sha384(message), sig))               # True
    print(ecdsa_verify_message(pub, message, sig, "sha384"))     # True

    sig[40] = sig[40] ^ 1
    print(ecdsa_verify_message(pub, message, sig, "sha384"))     # False

main()
```

## DER

X.509 and TLS carry signatures as a DER `SEQUENCE` of two `INTEGER` values.

- `sig_to_der(sig)` encodes a 64-byte signature. It raises `ValueError` for another length.
- `sig_from_der(der)` returns the 64-byte form, or an empty list when the input is malformed. It does not check that `r` and `s` are in range; `ecdsa_verify` does.

`sig_from_der` is not a fully strict DER parser: it also accepts a sequence length written in the long form (`30 81 xx`) where DER requires the short form. Do not rely on it to reject every non-canonical encoding.

```tigr
from p256 import public_key, ecdsa_sign_hash, ecdsa_verify, sig_to_der, sig_from_der

def main() -> None:
    priv: list[int] = [7] * 32        # demo key only
    digest: list[int] = [1] * 32
    sig = ecdsa_sign_hash(priv, digest, "sha256")

    der = sig_to_der(sig)
    back = sig_from_der(der)
    print(back == sig)                                  # True
    print(ecdsa_verify(public_key(priv), digest, back))    # True
    print(len(sig_from_der([48, 0])))                   # 0

main()
```
