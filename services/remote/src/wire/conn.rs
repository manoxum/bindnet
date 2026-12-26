//! Aperto de mão com chave partilhada e X25519 efémero; depois, AES-256-GCM por moldura.
use std::time::Duration;

use aes_gcm::aead::{AeadInPlace, KeyInit};
use aes_gcm::{Aes256Gcm, Nonce, Tag};
use anyhow::{Context, Result, bail, ensure};
use hmac::{Hmac, Mac};
use sha2::{Digest, Sha256};
use tokio::io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt, BufReader, ReadHalf, WriteHalf};
use tokio::time::timeout;
use x25519_dalek::{EphemeralSecret, PublicKey};

use super::frames::MAX_FRAME;

pub trait Stream: AsyncRead + AsyncWrite + Send + Unpin {}
impl<T: AsyncRead + AsyncWrite + Send + Unpin> Stream for T {}
pub type Raw = Box<dyn Stream>;

/// Meios anunciados no pedido.
pub const NETWORK: u8 = 1;
#[cfg(target_os = "linux")]
pub const BLUETOOTH: u8 = 2;

const MAGIC: &[u8] = b"BNRC";
const VERSION: u8 = 1;
const SIGNED: usize = 4 + 3 + 16 + 32;
const REQUEST: usize = SIGNED + 32;
const TAG: usize = 16;
const PATIENCE: Duration = Duration::from_secs(8);

/// O que os dois lados sabem de um acordo de controle.
#[derive(Clone)]
pub struct Secret {
    pub id: [u8; 16],
    pub key: [u8; 32],
    /// Este lado emitiu o emparelhamento.
    pub issuer: bool,
}

pub struct Reader {
    raw: BufReader<ReadHalf<Raw>>,
    cipher: Aes256Gcm,
    count: u64,
}

pub struct Writer {
    raw: WriteHalf<Raw>,
    cipher: Aes256Gcm,
    count: u64,
    buffer: Vec<u8>,
}

fn mac(key: &[u8; 32], label: &str, parts: &[&[u8]]) -> Hmac<Sha256> {
    let mut mac = <Hmac<Sha256> as Mac>::new_from_slice(key).expect("HMAC aceita qualquer tamanho");
    mac.update(label.as_bytes());
    parts.iter().for_each(|part| mac.update(part));
    mac
}

fn ephemeral() -> Result<EphemeralSecret> {
    // O sistema dá a aleatoriedade; sem ela não há ligação.
    struct System;
    impl aes_gcm::aead::rand_core::RngCore for System {
        fn next_u32(&mut self) -> u32 {
            let mut bytes = [0; 4];
            self.fill_bytes(&mut bytes);
            u32::from_ne_bytes(bytes)
        }
        fn next_u64(&mut self) -> u64 {
            let mut bytes = [0; 8];
            self.fill_bytes(&mut bytes);
            u64::from_ne_bytes(bytes)
        }
        fn fill_bytes(&mut self, dest: &mut [u8]) {
            getrandom::fill(dest).expect("o sistema não dá números aleatórios");
        }
        fn try_fill_bytes(&mut self, dest: &mut [u8]) -> Result<(), aes_gcm::aead::rand_core::Error> {
            self.fill_bytes(dest);
            Ok(())
        }
    }
    impl aes_gcm::aead::rand_core::CryptoRng for System {}
    Ok(EphemeralSecret::random_from_rng(System))
}

pub async fn dial(raw: Raw, medium: u8, secret: &Secret) -> Result<(Reader, Writer)> {
    timeout(PATIENCE, dial_now(raw, medium, secret)).await.context("o outro nó não respondeu ao aperto de mão")?
}

async fn dial_now(mut raw: Raw, medium: u8, secret: &Secret) -> Result<(Reader, Writer)> {
    let private = ephemeral()?;
    let mut request = [MAGIC, &[VERSION, medium, secret.issuer as u8], &secret.id, PublicKey::from(&private).as_bytes()].concat();
    let proof = mac(&secret.key, "client", &[&request]).finalize().into_bytes();
    request.extend(proof);
    raw.write_all(&request).await?;
    raw.flush().await?;
    let mut response = [0; 64];
    raw.read_exact(&mut response).await.context("o outro nó recusou a ligação")?;
    let public: [u8; 32] = response[..32].try_into().unwrap();
    mac(&secret.key, "server", &[&request, &public]).verify_slice(&response[32..]).ok().context("o outro lado não provou ter a chave deste acordo")?;
    derive(raw, private, public, &secret.key, &request, &response, true)
}

/// Atende um pedido; `find` devolve o acordo desse emparelhamento.
pub async fn accept(raw: Raw, find: impl Fn(&[u8; 16]) -> Option<Secret>) -> Result<(Reader, Writer, [u8; 16], u8)> {
    timeout(PATIENCE, accept_now(raw, find)).await.context("pedido incompleto")?
}

async fn accept_now(mut raw: Raw, find: impl Fn(&[u8; 16]) -> Option<Secret>) -> Result<(Reader, Writer, [u8; 16], u8)> {
    let mut request = [0; REQUEST];
    raw.read_exact(&mut request).await?;
    ensure!(&request[..4] == MAGIC && request[4] == VERSION, "protocolo de controle desconhecido");
    let id: [u8; 16] = request[7..23].try_into().unwrap();
    let Some(secret) = find(&id) else { bail!("pedido sem acordo de controle válido") };
    mac(&secret.key, "client", &[&request[..SIGNED]]).verify_slice(&request[SIGNED..]).ok().context("pedido sem acordo de controle válido")?;
    ensure!(request[6] != secret.issuer as u8, "pedido refletido");
    let public: [u8; 32] = request[23..SIGNED].try_into().unwrap();
    let private = ephemeral()?;
    let mut response = PublicKey::from(&private).as_bytes().to_vec();
    let proof = mac(&secret.key, "server", &[&request, &response]).finalize().into_bytes();
    response.extend(proof);
    raw.write_all(&response).await?;
    raw.flush().await?;
    let (reader, writer) = derive(raw, private, public, &secret.key, &request, &response, false)?;
    Ok((reader, writer, id, request[5]))
}

fn derive(raw: Raw, private: EphemeralSecret, public: [u8; 32], key: &[u8; 32], request: &[u8], response: &[u8], dialed: bool) -> Result<(Reader, Writer)> {
    let shared = private.diffie_hellman(&PublicKey::from(public));
    ensure!(shared.was_contributory(), "chave pública inválida");
    let transcript = Sha256::new().chain_update(request).chain_update(response).finalize();
    let mut keys = [0; 64];
    hkdf::Hkdf::<Sha256>::new(Some(key), shared.as_bytes())
        .expand_multi_info(&[b"bindnet-control-v1", &transcript], &mut keys)
        .ok()
        .context("derivação da chave")?;
    let (mine, theirs) = if dialed {
        keys.split_at(32)
    } else {
        let (a, b) = keys.split_at(32);
        (b, a)
    };
    let cipher = |key: &[u8]| Aes256Gcm::new_from_slice(key).expect("a chave tem 32 bytes");
    let (sender, receiver) = (cipher(mine), cipher(theirs));
    let (read, write) = tokio::io::split(raw);
    Ok((
        Reader { raw: BufReader::with_capacity(64 << 10, read), cipher: receiver, count: 0 },
        Writer { raw: write, cipher: sender, count: 0, buffer: Vec::new() },
    ))
}

fn nonce(count: &mut u64) -> [u8; 12] {
    let mut value = [0; 12];
    value[4..].copy_from_slice(&count.to_be_bytes());
    *count += 1;
    value
}

impl Reader {
    /// Moldura seguinte: tipo e conteúdo.
    pub async fn read(&mut self) -> Result<(u8, Vec<u8>)> {
        let size = self.raw.read_u32().await? as usize;
        ensure!((1 + TAG..=MAX_FRAME).contains(&size), "moldura inválida");
        let mut frame = vec![0; size];
        self.raw.read_exact(&mut frame).await?;
        let tag = Tag::clone_from_slice(&frame[size - TAG..]);
        frame.truncate(size - TAG);
        let nonce = nonce(&mut self.count);
        self.cipher.decrypt_in_place_detached(Nonce::from_slice(&nonce), b"", &mut frame, &tag).ok().context("moldura alterada ou fora de ordem")?;
        let kind = frame.remove(0);
        Ok((kind, frame))
    }
}

impl Writer {
    pub async fn write(&mut self, kind: u8, data: &[u8]) -> Result<()> {
        let size = 1 + data.len() + TAG;
        ensure!(size <= MAX_FRAME, "moldura demasiado grande");
        self.buffer.clear();
        self.buffer.extend((size as u32).to_be_bytes());
        self.buffer.push(kind);
        self.buffer.extend(data);
        let nonce = nonce(&mut self.count);
        let tag = self.cipher.encrypt_in_place_detached(Nonce::from_slice(&nonce), b"", &mut self.buffer[4..]).ok().context("cifra")?;
        self.buffer.extend(tag);
        self.raw.write_all(&self.buffer).await?;
        self.raw.flush().await?;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn secret(issuer: bool, fill: u8) -> Secret {
        Secret { id: [7; 16], key: [fill; 32], issuer }
    }

    async fn connect(client: Secret, server: Secret) -> (Result<(Reader, Writer)>, Result<(Reader, Writer, [u8; 16], u8)>) {
        let (a, b) = tokio::io::duplex(1 << 20);
        tokio::join!(dial(Box::new(a), NETWORK, &client), accept(Box::new(b), |id| (*id == server.id).then(|| server.clone())))
    }

    #[tokio::test]
    async fn frames_travel_both_ways() {
        let (a, b) = connect(secret(true, 1), secret(false, 1)).await;
        let ((mut ar, mut aw), (mut br, mut bw, id, medium)) = (a.unwrap(), b.unwrap());
        assert_eq!((id, medium), ([7; 16], NETWORK));
        for size in [0, 8, 70_000] {
            aw.write(5, &vec![7; size]).await.unwrap();
            assert_eq!(br.read().await.unwrap(), (5, vec![7; size]));
            bw.write(6, &vec![8; size]).await.unwrap();
            assert_eq!(ar.read().await.unwrap(), (6, vec![8; size]));
        }
    }

    #[tokio::test]
    async fn refuses_wrong_key_and_reflection() {
        for (client, server) in [(secret(true, 1), secret(false, 2)), (secret(true, 1), secret(true, 1))] {
            let (a, b) = connect(client, server).await;
            assert!(a.is_err() && b.is_err());
        }
    }
}
