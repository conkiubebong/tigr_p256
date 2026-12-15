# Module map

**tigr_p256**: P-256 ECDH and ECDSA.

- Distribution: `tigr_p256`. Import: `p256`.
- Dependencies: `tigr_sha256` (`sha2.new_hasher`, `subtle.ct_eq_bytes`), `tigr_hmac` (`hmac.Hmac`).

## Capabilities

| Task | Public API | Source owner |
| --- | --- | --- |
| ECDH, ECDSA, DER, key checks | see [docs](docs/README.md) | `p256/__init__.tg` |
| Group arithmetic, SEC1 points | `Curve`, `Pt` | `p256/_curve.tg` |
| Montgomery modular arithmetic | `Mont` | `p256/_mont.tg` |

## Source ownership and imports

- `p256/__init__.tg`: `p256._curve`, `p256._mont`, `hmac`, `sha2`, `subtle`.
- `p256/_curve.tg`: `p256._mont`.
- `p256/_mont.tg`: no imports.
