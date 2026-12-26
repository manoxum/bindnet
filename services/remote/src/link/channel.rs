use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};
use std::time::Duration;

use tokio::sync::Notify;
use tokio::time::{Instant, interval, timeout};

use super::queue::Queue;
use crate::wire::conn::{Reader, Writer};
use crate::wire::frames::{PING, PONG};

const PING_EVERY: Duration = Duration::from_secs(1);
/// Sem nada recebido durante este tempo, o canal caiu.
const DEAD_AFTER: Duration = Duration::from_secs(5);
/// Até à primeira medição, um canal não é preferido.
const UNKNOWN: Duration = Duration::from_secs(1);

/// Por onde passa um canal. Dois canais com o mesmo `name` partilham o meio físico deste
/// lado: não servem para separar controle e ficheiros.
#[derive(Clone, Debug, PartialEq)]
pub struct Medium {
    pub kind: &'static str,
    pub name: String,
}

#[derive(Default)]
struct Timing {
    rtt: Option<Duration>,
    base: Duration,
}

/// Um canal vivo até outro nó.
pub struct Link {
    pub medium: Medium,
    /// Extremos da ligação: o mesmo caminho não precisa de dois canais.
    pub path: String,
    /// Endereço do outro lado, para não voltar a ligar-lhe.
    pub remote: String,
    pub dialed: bool,
    queue: Queue,
    timing: Mutex<Timing>,
    started: Instant,
    closed: AtomicBool,
    closing: Notify,
}

impl Link {
    pub fn new(medium: Medium, path: String, remote: String, dialed: bool) -> Arc<Link> {
        Arc::new(Link {
            medium,
            path,
            remote,
            dialed,
            queue: Queue::default(),
            timing: Mutex::default(),
            started: Instant::now(),
            closed: AtomicBool::new(false),
            closing: Notify::new(),
        })
    }

    /// Serve o canal até cair; `receive` é chamado por ordem.
    pub async fn run(&self, mut reader: Reader, writer: Writer, mut receive: impl FnMut(u8, Vec<u8>)) {
        let read = async {
            while let Ok(Ok((kind, data))) = timeout(DEAD_AFTER, reader.read()).await {
                match kind {
                    PING => self.queue.control(PONG, data),
                    PONG => self.measure(&data),
                    _ => receive(kind, data),
                }
            }
        };
        tokio::select! {
            _ = read => {}
            _ = self.write(writer) => {}
            _ = self.ping() => {}
            _ = self.closing.notified() => {}
        }
        self.closed.store(true, Ordering::Relaxed);
    }

    async fn write(&self, mut writer: Writer) {
        loop {
            let (kind, data) = self.queue.next().await;
            if !matches!(timeout(DEAD_AFTER, writer.write(kind, &data)).await, Ok(Ok(()))) {
                return;
            }
        }
    }

    async fn ping(&self) {
        let mut ticks = interval(PING_EVERY);
        loop {
            ticks.tick().await;
            self.queue.control(PING, (self.started.elapsed().as_micros() as u64).to_be_bytes().to_vec());
        }
    }

    fn measure(&self, data: &[u8]) {
        let Ok(sent) = data.try_into().map(u64::from_be_bytes) else { return };
        let Some(sample) = self.started.elapsed().checked_sub(Duration::from_micros(sent)) else { return };
        let mut timing = self.timing.lock().unwrap();
        match timing.rtt {
            None => (timing.rtt, timing.base) = (Some(sample), sample),
            Some(rtt) => {
                timing.rtt = Some((rtt * 3 + sample) / 4);
                // Sobe devagar: a rota pode ter mudado.
                timing.base = if sample < timing.base { sample } else { (timing.base * 63 + sample) / 64 };
            }
        }
    }

    /// Tempo de ida e volta suavizado.
    pub fn rtt(&self) -> Duration {
        self.measured().unwrap_or(UNKNOWN)
    }

    /// `None` até à primeira medição.
    pub fn measured(&self) -> Option<Duration> {
        self.timing.lock().unwrap().rtt
    }

    /// Tempo de ida e volta com o canal livre.
    pub fn base(&self) -> Duration {
        self.timing.lock().unwrap().base
    }

    pub fn send(&self, kind: u8, data: Vec<u8>) {
        self.queue.control(kind, data);
    }

    /// `false` se o canal não está a acompanhar.
    pub fn send_media(&self, kind: u8, data: Vec<u8>, limit: usize) -> bool {
        self.queue.media(kind, data, limit)
    }

    pub fn send_bulk(&self, kind: u8, data: Vec<u8>) {
        self.queue.bulk(kind, data);
    }

    pub fn alive(&self) -> bool {
        !self.closed.load(Ordering::Relaxed)
    }

    pub fn close(&self) {
        self.closed.store(true, Ordering::Relaxed);
        self.closing.notify_one();
    }
}
