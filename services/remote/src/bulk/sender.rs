use std::collections::{HashMap, VecDeque};
use std::sync::{Arc, Mutex};
use std::time::Duration;

use anyhow::{Result, bail};
use tokio::io::{AsyncRead, AsyncReadExt, AsyncSeek, AsyncSeekExt};
use tokio::sync::Notify;
use tokio::time::{Instant, sleep, timeout};

use super::pace::Pace;
use crate::link::{Link, Set};
use crate::wire::frames::{self, ACK, CHUNK, END, OFFER};
use crate::wire::messages::{FileNotice, encode};

/// Sem confirmações, de quanto em quanto se volta a olhar para os canais.
const TICK: Duration = Duration::from_millis(2);
/// O pedido repete-se: um canal pode cair com ele a caminho.
const ASK_AGAIN: Duration = Duration::from_secs(3);
const ASKS: usize = 7;
const LOST_AFTER: Duration = Duration::from_secs(30);

/// A ligação falhou, não o ficheiro: pode tentar-se por outro caminho.
#[derive(Debug)]
pub struct Lost;

impl std::fmt::Display for Lost {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        f.write_str("a ligação ao outro nó perdeu-se")
    }
}

impl std::error::Error for Lost {}

pub trait Source: AsyncRead + AsyncSeek + Send + Unpin {}
impl<T: AsyncRead + AsyncSeek + Send + Unpin> Source for T {}

struct Flight {
    size: usize,
    link: Arc<Link>,
    shared: bool,
    sent: Instant,
}

#[derive(Default)]
struct Job {
    size: u64,
    next: u64,
    retry: VecDeque<(u64, usize)>,
    flying: HashMap<u64, Flight>,
    acked: u64,
    accepted: bool,
    failure: Option<String>,
    paces: Vec<(Arc<Link>, Pace)>,
}

/// Envia um ficheiro de cada vez a um nó.
pub struct Sender {
    links: Arc<Set>,
    turn: tokio::sync::Mutex<u32>,
    job: Mutex<(u32, Job)>,
    progress: Notify,
}

impl Sender {
    pub fn new(links: Arc<Set>) -> Sender {
        // Um agente reiniciado não pode repetir ids que o outro lado ainda recorda.
        let first = getrandom::u32().unwrap_or(1);
        Sender { links, turn: tokio::sync::Mutex::new(first), job: Mutex::default(), progress: Notify::new() }
    }

    /// Só volta quando o outro lado confirma o ficheiro inteiro. Largar o futuro cancela.
    pub async fn send(&self, source: &mut dyn Source, name: &str, size: u64, moved: impl Fn(u64)) -> Result<()> {
        let mut turn = self.turn.lock().await;
        *turn = turn.wrapping_add(1);
        let id = *turn;
        *self.job.lock().unwrap() = (id, Job { size, ..Job::default() });
        let guard = Cancel { sender: self, id };
        self.ask(id, name, size).await?;
        let result = self.pump(id, source, moved).await;
        if result.is_ok() {
            std::mem::forget(guard);
        }
        result
    }

    async fn ask(&self, id: u32, name: &str, size: u64) -> Result<()> {
        let offer = encode(&FileNotice { id, name: name.into(), size, error: String::new() });
        for _ in 0..ASKS {
            self.links.send(OFFER, offer.clone());
            let answered = async {
                loop {
                    match &self.job.lock().unwrap().1 {
                        Job { failure: Some(problem), .. } => bail!("{problem}"),
                        Job { accepted: true, .. } => return Ok(()),
                        _ => {}
                    }
                    self.progress.notified().await;
                }
            };
            if let Ok(answer) = timeout(ASK_AGAIN, answered).await {
                return answer;
            }
        }
        bail!(Lost)
    }

    async fn pump(&self, id: u32, source: &mut dyn Source, moved: impl Fn(u64)) -> Result<()> {
        let mut connected = Instant::now();
        let mut reported = 0;
        loop {
            let acked = {
                let job = &self.job.lock().unwrap().1;
                if let Some(problem) = &job.failure {
                    bail!("{problem}");
                }
                if job.acked == job.size {
                    moved(job.size);
                    return Ok(());
                }
                job.acked
            };
            if acked != reported {
                moved(acked);
                reported = acked;
            }
            match self.reserve() {
                Next::Send(offset, size, link) => {
                    let mut data = vec![0; size];
                    source.seek(std::io::SeekFrom::Start(offset)).await?;
                    source.read_exact(&mut data).await?;
                    link.send_bulk(CHUNK, frames::chunk(id, offset, &data));
                    connected = Instant::now();
                    continue;
                }
                Next::Wait => connected = Instant::now(),
                Next::Offline if connected.elapsed() > LOST_AFTER => bail!(Lost),
                Next::Offline => {}
            }
            tokio::select! {
                _ = self.progress.notified() => {}
                _ = sleep(TICK) => {}
            }
        }
    }

    /// Escolhe o bloco seguinte e o canal que lhe cabe agora.
    fn reserve(&self) -> Next {
        let Some(route) = self.links.bulk() else { return Next::Offline };
        let job = &mut self.job.lock().unwrap().1;
        let lost: Vec<u64> = job.flying.iter().filter(|(_, flight)| !flight.link.alive()).map(|(offset, _)| *offset).collect();
        for offset in lost {
            let flight = job.flying.remove(&offset).unwrap();
            job.retry.push_back((offset, flight.size));
        }
        job.paces.retain(|(link, _)| link.alive());
        let in_flight = job.flying.values().filter(|flight| Arc::ptr_eq(&flight.link, &route.link)).map(|flight| flight.size).sum();
        let at = job.paces.iter().position(|(link, _)| Arc::ptr_eq(link, &route.link)).unwrap_or_else(|| {
            job.paces.push((route.link.clone(), Pace::new()));
            job.paces.len() - 1
        });
        let Some(wanted) = job.paces[at].1.next(route.shared, in_flight) else { return Next::Wait };
        let (offset, size) = match job.retry.pop_front() {
            Some(part) => part,
            None if job.next < job.size => {
                let size = (job.size - job.next).min(wanted as u64) as usize;
                job.next += size as u64;
                (job.next - size as u64, size)
            }
            None => return Next::Wait,
        };
        job.flying.insert(offset, Flight { size, link: route.link.clone(), shared: route.shared, sent: Instant::now() });
        Next::Send(offset, size, route.link)
    }

    /// Trata ANSWER, ACK e END do que este lado envia.
    pub fn receive(&self, kind: u8, data: &[u8]) {
        let (current, job) = &mut *self.job.lock().unwrap();
        if kind == ACK {
            let Some((id, offset, _)) = frames::read_chunk(data) else { return };
            if id != *current {
                return;
            }
            let Some(flight) = job.flying.remove(&offset) else { return };
            if let Some((link, pace)) = job.paces.iter_mut().find(|(link, _)| Arc::ptr_eq(link, &flight.link)) {
                pace.acked(flight.shared, flight.size, flight.sent, link.base());
            }
            job.acked += flight.size as u64;
        } else {
            let Ok(notice) = serde_json::from_slice::<FileNotice>(data) else { return };
            if notice.id != *current {
                return;
            }
            match notice.error.is_empty() {
                false => job.failure = Some(notice.error),
                true => job.accepted |= kind != END,
            }
        }
        self.progress.notify_one();
    }
}

enum Next {
    Send(u64, usize, Arc<Link>),
    Wait,
    Offline,
}

/// Avisa o outro lado se o envio acaba antes do fim.
struct Cancel<'a> {
    sender: &'a Sender,
    id: u32,
}

impl Drop for Cancel<'_> {
    fn drop(&mut self) {
        self.sender.job.lock().unwrap().0 = 0;
        self.sender.links.send(END, encode(&FileNotice { id: self.id, error: "cancelado".into(), ..FileNotice::default() }));
    }
}
