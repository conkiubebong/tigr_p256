# Keys and ECDH

## Private keys

A private key is 32 bytes, read as a big-endian integer in `1 .. n-1`, where `n` is the order of the P-256 group. `is_valid_private_key(priv)` returns `True` for such a value and `False` otherwise, including for a wrong length.

The module has no secure random source. Take 32 bytes from a cryptographically secure generator and draw again until `is_valid_private_key` accepts them (rejection sampling). Do not reduce or patch a rejected value.

## Public keys

| Function | Result |
|---|---|
| `public_key(priv)` | 65 bytes, `04 X Y` (uncompressed SEC1) |
| `public_key_compressed(priv)` | 33 bytes, `02 X` or `03 X` |
| `parse_public_key(data)` | accepts either form, checks that the point is on the curve, returns the 65-byte form |

All three raise `ValueError` for invalid input.

## Shared secret

`ecdh(priv, peer_public)` takes the peer's key in either form and returns the 32-byte X coordinate of `priv * peer_public`, the value TLS and Go's `crypto/ecdh` use. It raises `ValueError` for an invalid private key or public key.

The result is the raw coordinate. Pass it through a key derivation function before using it as a key; this module does not include one.

```tigr
from p256 import is_valid_private_key, public_key_compressed, parse_public_key, ecdh

def main() -> None:
    alice: list[int] = [11] * 32      # demo keys only
    bob: list[int] = [23] * 32
    print(is_valid_private_key(alice) and is_valid_private_key(bob))    # True

    alice_pub = public_key_compressed(alice)
    bob_pub = public_key_compressed(bob)
    print(len(alice_pub))                        # 33
    print(len(parse_public_key(alice_pub)))      # 65

    print(ecdh(alice, bob_pub) == ecdh(bob, alice_pub))    # True

    try:
        parse_public_key([4] + [1] * 64)         # not on the curve
    except ValueError:
        print("rejected")

main()
```
