use std::io::Cursor;
use std::sync::atomic::Ordering::Relaxed;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use tokio::sync::mpsc;
use tokio::time::{Instant, sleep, timeout};

use super::{Receiver, Sender, Target};
use crate::link::Set;
use crate::link::road::{Receive, Road, build};
use crate::wire::frames::{self, ACK, ANSWER, CHUNK, END, KEY, OFFER};

const MB: f64 = 1048576.0;

#[derive(Clone, Default)]
struct Memory(Arc<Mutex<(Vec<u8>, bool)>>);

impl Target for Memory {
    fn write_at(&mut self, data: &[u8], offset: u64) -> std::io::Result<()> {
        self.0.lock().unwrap().0[offset as usize..][..data.len()].copy_from_slice(data);
        Ok(())
    }
    fn finish(self: Box<Self>) -> std::io::Result<()> {
        self.0.lock().unwrap().1 = true;
        Ok(())
    }
}

struct Side {
    set: Arc<Set>,
    sender: Arc<Sender>,
    receiver: Arc<Receiver>,
    keys: mpsc::UnboundedSender<Instant>,
}

impl Side {
    fn new(issuer: bool, target: Option<Memory>) -> (Side, mpsc::UnboundedReceiver<Instant>) {
        let set = Set::new(issuer);
        let (keys, pressed) = mpsc::unbounded_channel();
        let open = move |_: &str, size: u64| {
            let target = target.clone().ok_or("recusado")?;
            *target.0.lock().unwrap() = (vec![0; size as usize], false);
            Ok(Box::new(target) as Box<dyn Target>)
        };
        let side = Side { sender: Arc::new(Sender::new(set.clone())), receiver: Arc::new(Receiver::new(set.clone(), Box::new(open))), set, keys };
        (side, pressed)
    }

    fn receive(&self) -> Receive {
        let (sender, receiver, keys) = (self.sender.clone(), self.receiver.clone(), self.keys.clone());
        Box::new(move |link, kind, data| match kind {
            OFFER | CHUNK => receiver.receive(link, kind, &data),
            ANSWER | ACK => sender.receive(kind, &data),
            END => {
                sender.receive(kind, &data);
                receiver.receive(link, kind, &data);
            }
            KEY => drop(keys.send(Instant::now())),
            _ => {}
        })
    }
}

async fn road(name: &str, rate: f64, delay: u64, a: &Side, b: &Side) -> Road {
    build(name, rate, delay, &a.set, &b.set, a.receive(), b.receive()).await
}

fn payload(size: usize) -> Vec<u8> {
    (0..size).map(|i| (i * 31 + i / 977) as u8).collect()
}

/// Carrega em teclas a cada 5 ms; devolve o percentil 95 do atraso.
async fn typing(a: &Side, pressed: &mut mpsc::UnboundedReceiver<Instant>, during: u64) -> Duration {
    let mut delays = vec![];
    let end = Instant::now() + Duration::from_millis(during);
    while Instant::now() < end {
        let sent = Instant::now();
        a.set.send(KEY, frames::code(30, delays.len() % 2 == 0));
        delays.push(pressed.recv().await.unwrap() - sent);
        sleep(Duration::from_millis(5)).await;
    }
    a.set.send(KEY, frames::code(30, false));
    pressed.recv().await;
    delays.sort();
    delays[delays.len() * 95 / 100]
}

fn start(a: &Side, data: &[u8]) -> tokio::task::JoinHandle<anyhow::Result<()>> {
    let (sender, data) = (a.sender.clone(), data.to_vec());
    tokio::spawn(async move { sender.send(&mut Cursor::new(&data), "f", data.len() as u64, |_| {}).await })
}

/// O ficheiro foge do canal rápido enquanto se controla e volta quando se para.
#[tokio::test(start_paused = true)]
async fn files_yield_the_fast_link() {
    let (data, target) = (payload(14 << 20), Memory::default());
    let ((a, _), (b, mut pressed)) = (Side::new(true, None), Side::new(false, Some(target.clone())));
    let fast = road("cabo", 40.0 * MB, 1, &a, &b).await;
    let slow = road("bluetooth", 2.0 * MB, 8, &a, &b).await;
    sleep(Duration::from_millis(1200)).await;
    typing(&a, &mut pressed, 50).await;
    let sent = start(&a, &data);
    let before = (fast.passed.load(Relaxed), slow.passed.load(Relaxed));
    typing(&a, &mut pressed, 3000).await;
    let (on_fast, on_slow) = (fast.passed.load(Relaxed) - before.0, slow.passed.load(Relaxed) - before.1);
    assert!(on_fast < 200 << 10 && on_slow > 5 << 20, "a controlar: {on_fast} bytes no rápido, {on_slow} no lento");
    let (before, stopped) = (fast.passed.load(Relaxed), Instant::now());
    sent.await.unwrap().unwrap();
    let back = fast.passed.load(Relaxed) - before;
    assert!(back > 4 << 20, "parado: só {back} bytes voltaram ao canal rápido");
    assert!(stopped.elapsed() < Duration::from_secs(4), "{:?}", stopped.elapsed());
    assert!(*target.0.lock().unwrap() == (data, true));
}

/// Com um só canal, escrever e enviar ao mesmo tempo não atrasa as teclas, e o ficheiro anda.
async fn stays_responsive(rate: f64) {
    let ((a, _), (b, mut pressed)) = (Side::new(true, None), Side::new(false, Some(Memory::default())));
    let only = road("wifi", rate * MB, 2, &a, &b).await;
    sleep(Duration::from_millis(1200)).await;
    let alone = typing(&a, &mut pressed, 300).await;
    let sent = start(&a, &payload(60 << 20));
    sleep(Duration::from_millis(500)).await;
    let before = only.passed.load(Relaxed);
    let shared = typing(&a, &mut pressed, 1500).await;
    let used = (only.passed.load(Relaxed) - before) as f64 / (rate * MB * 1.5);
    println!("{rate} MB/s: tecla {alone:?} sozinha, {shared:?} com ficheiro, canal a {:.0} %", used * 100.0);
    assert!(shared < alone + Duration::from_millis(12));
    assert!((0.25..0.8).contains(&used));
    sent.abort();
}

#[tokio::test(start_paused = true)]
async fn single_slow_link_stays_responsive() {
    stays_responsive(1.0).await;
}

#[tokio::test(start_paused = true)]
async fn single_medium_link_stays_responsive() {
    stays_responsive(4.0).await;
}

#[tokio::test(start_paused = true)]
async fn single_fast_link_stays_responsive() {
    stays_responsive(30.0).await;
}

#[tokio::test(start_paused = true)]
async fn survives_losing_a_link() {
    let (data, target) = (payload(8 << 20), Memory::default());
    let ((a, _), (b, _pressed)) = (Side::new(true, None), Side::new(false, Some(target.clone())));
    let first = road("cabo", 8.0 * MB, 1, &a, &b).await;
    let _second = road("wifi", 8.0 * MB, 5, &a, &b).await;
    sleep(Duration::from_millis(1200)).await;
    let sent = start(&a, &data);
    sleep(Duration::from_millis(300)).await;
    first.near.close();
    timeout(Duration::from_secs(10), sent).await.unwrap().unwrap().unwrap();
    assert!(*target.0.lock().unwrap() == (data, true));
}

#[tokio::test(start_paused = true)]
async fn refusal_and_cancel() {
    let ((a, _), (b, _)) = (Side::new(true, None), Side::new(false, None));
    let _road = road("wifi", MB, 1, &a, &b).await;
    let refused = start(&a, &payload(10)).await.unwrap().unwrap_err();
    assert_eq!(refused.to_string(), "recusado");

    let target = Memory::default();
    let ((a, _), (b, _pressed)) = (Side::new(true, None), Side::new(false, Some(target.clone())));
    let _road = road("wifi", MB, 1, &a, &b).await;
    let sent = start(&a, &payload(4 << 20));
    sleep(Duration::from_millis(500)).await;
    sent.abort();
    sleep(Duration::from_millis(500)).await;
    assert!(!target.0.lock().unwrap().1 && Arc::strong_count(&target.0) == 2, "o que chegou a meio tem de ser largado");
}
