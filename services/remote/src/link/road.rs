//! Canal simulado para testes, em tempo simulado: débito e atraso fixos em cada sentido.
use std::sync::Arc;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::Duration;

use tokio::io::{AsyncReadExt, AsyncWriteExt, DuplexStream, ReadHalf, WriteHalf, duplex, split};
use tokio::sync::mpsc;
use tokio::time::{Instant, sleep_until};

use super::{Link, Medium, Set};
use crate::wire::conn::{self, NETWORK, Secret};

pub struct Road {
    pub passed: Arc<AtomicU64>,
    pub near: Arc<Link>,
}

async fn relay(mut from: ReadHalf<DuplexStream>, mut to: WriteHalf<DuplexStream>, rate: f64, delay: Duration, passed: Arc<AtomicU64>) {
    let (parcels, mut arriving) = mpsc::unbounded_channel::<(Instant, Vec<u8>)>();
    tokio::spawn(async move {
        while let Some((at, data)) = arriving.recv().await {
            sleep_until(at).await;
            if to.write_all(&data).await.is_err() {
                return;
            }
        }
    });
    let mut free = Instant::now();
    // Parcelas de meio milissegundo, para os ensaios não demorarem.
    let mut buffer = vec![0; ((rate / 2000.0) as usize).clamp(1500, 16 << 10)];
    while let Ok(size @ 1..) = from.read(&mut buffer).await {
        passed.fetch_add(size as u64, Ordering::Relaxed);
        free = free.max(Instant::now()) + Duration::from_secs_f64(size as f64 / rate);
        let _ = parcels.send((free + delay, buffer[..size].to_vec()));
        // Os temporizadores têm resolução de 1 ms: só se espera com mais do que isso em fila.
        sleep_until(free.checked_sub(Duration::from_millis(2)).unwrap_or(free)).await;
    }
}

pub type Receive = Box<dyn FnMut(&Arc<Link>, u8, Vec<u8>) + Send>;

/// Liga dois nós por um canal com `rate` bytes por segundo e `delay` em cada sentido.
pub async fn build(name: &str, rate: f64, delay_ms: u64, a: &Arc<Set>, b: &Arc<Set>, mut on_a: Receive, mut on_b: Receive) -> Road {
    let ((near, near_end), (far_end, far)) = (duplex(32 << 10), duplex(32 << 10));
    let passed = Arc::new(AtomicU64::new(0));
    let ((nr, nw), (fr, fw)) = (split(near_end), split(far_end));
    let delay = Duration::from_millis(delay_ms);
    tokio::spawn(relay(nr, fw, rate, delay, passed.clone()));
    tokio::spawn(relay(fr, nw, rate, delay, passed.clone()));
    let secret = |issuer| Secret { id: [1; 16], key: [2; 32], issuer };
    let mine = secret(true);
    let (dialed, accepted) = tokio::join!(conn::dial(Box::new(near), NETWORK, &mine), conn::accept(Box::new(far), |_| Some(secret(false))));
    let ((ar, aw), (br, bw, ..)) = (dialed.unwrap(), accepted.unwrap());
    let medium = Medium { kind: "network", name: name.into() };
    let near = Link::new(medium.clone(), name.into(), name.into(), true);
    let far = Link::new(medium, name.into(), name.into(), false);
    a.add(near.clone());
    b.add(far.clone());
    let (link, other) = (near.clone(), far.clone());
    tokio::spawn(async move { link.clone().run(ar, aw, |kind, data| on_a(&link, kind, data)).await });
    tokio::spawn(async move { other.clone().run(br, bw, |kind, data| on_b(&other, kind, data)).await });
    Road { passed, near }
}
