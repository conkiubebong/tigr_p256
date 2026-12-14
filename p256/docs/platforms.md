# Platforms and performance

## Platforms

Verified targets are Windows x64 and Linux x64. The tests have passed on Windows x64 and as a native Linux x64 binary under WSL Debian. Other targets have not been verified.

## Performance

Native release build, DaoMai 0.2.4, Windows x64, measured with the [benchmark](testing.md#benchmark) on one machine:

| Operation | Time |
|---|---|
| Public key | about 44 ms |
| ECDH | about 40 ms |
| ECDSA sign | about 41 ms |
| ECDSA verify | about 79 ms |
