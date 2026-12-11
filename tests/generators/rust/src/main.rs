// Cross-checks tests/vectors/p256.txt (Go) with RustCrypto p256, and writes
// tests/vectors/p256_rfc6979.txt: deterministic ECDSA signatures (RFC 6979,
// HMAC-SHA256) that the Tigr code must reproduce byte for byte.
// Usage: cargo run --release -- ../../vectors/p256.txt ../../vectors/p256_rfc6979.txt
use p256::ecdsa::signature::hazmat::{PrehashSigner, PrehashVerifier};
use p256::ecdsa::{Signature, SigningKey, VerifyingKey};
use p256::elliptic_curve::sec1::ToEncodedPoint;
use p256::{PublicKey, SecretKey};
use sha2::{Digest, Sha256};

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let text = std::fs::read_to_string(&args[1]).unwrap();
    let mut out = String::new();
    let mut n = 0;
    let mut privs: Vec<Vec<u8>> = vec![];
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        match f[0] {
            "pub" => {
                let sk = SecretKey::from_slice(&hex::decode(f[1]).unwrap()).unwrap();
                assert_eq!(hex::encode(sk.public_key().to_encoded_point(false).as_bytes()), f[2]);
                privs.push(hex::decode(f[1]).unwrap());
            }
            "ecdh" => {
                let sk = SecretKey::from_slice(&hex::decode(f[1]).unwrap()).unwrap();
                let pk = PublicKey::from_sec1_bytes(&hex::decode(f[2]).unwrap()).unwrap();
                let s = p256::ecdh::diffie_hellman(sk.to_nonzero_scalar(), pk.as_affine());
                assert_eq!(hex::encode(s.raw_secret_bytes()), f[3]);
            }
            "verify" => {
                let vk = VerifyingKey::from_sec1_bytes(&hex::decode(f[1]).unwrap()).unwrap();
                let digest = hex::decode(f[2]).unwrap();
                let sig = Signature::from_slice(&hex::decode(f[3]).unwrap());
                let ok = match sig {
                    Ok(s) => vk.verify_prehash(&digest, &s).is_ok(),
                    Err(_) => false,
                };
                assert_eq!(ok, f[4] == "1", "{}", line);
            }
            _ => panic!("kind"),
        }
        n += 1;
    }
    for (i, p) in privs.iter().enumerate() {
        let sk = SigningKey::from_slice(p).unwrap();
        for m in 0..4u8 {
            let msg = vec![m; (i * 7 + m as usize * 13) % 90];
            let d = Sha256::digest(&msg);
            let sig: Signature = sk.sign_prehash(&d).unwrap();
            out.push_str(&format!("sign6979\t{}\t{}\t{}\n", hex::encode(p), hex::encode(d), hex::encode(sig.to_bytes())));
        }
    }
    std::fs::write(&args[2], out).unwrap();
    println!("rust p256 agrees on {} Go vectors and wrote RFC 6979 signatures", n);
}
