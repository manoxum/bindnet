use std::collections::VecDeque;
use std::sync::Mutex;

use tokio::sync::Notify;

use crate::wire::frames::{self, MOTION, POINTER};

pub type Frame = (u8, Vec<u8>);

/// O que espera para sair: primeiro o controle, depois imagem e som, por fim ficheiros.
/// Movimentos por enviar juntam-se num só, por isso um canal ocupado nunca acumula atraso.
#[derive(Default)]
pub struct Queue {
    waiting: Mutex<Waiting>,
    ready: Notify,
}

#[derive(Default)]
struct Waiting {
    control: VecDeque<Frame>,
    media: VecDeque<Frame>,
    media_bytes: usize,
    bulk: VecDeque<Frame>,
}

impl Queue {
    pub fn control(&self, kind: u8, data: Vec<u8>) {
        let mut waiting = self.waiting.lock().unwrap();
        match waiting.control.back_mut() {
            Some((MOTION, last)) if kind == MOTION => {
                if let (Some((ax, ay)), Some((bx, by))) = (frames::read_motion(last), frames::read_motion(&data)) {
                    *last = frames::motion(ax + bx, ay + by);
                }
            }
            Some((POINTER, last)) if kind == POINTER => *last = data,
            _ => waiting.control.push_back((kind, data)),
        }
        self.ready.notify_one();
    }

    /// Recusa quando já há mais de `limit` bytes à espera; uma moldura sozinha passa sempre.
    pub fn media(&self, kind: u8, data: Vec<u8>, limit: usize) -> bool {
        let mut waiting = self.waiting.lock().unwrap();
        if waiting.media_bytes > 0 && waiting.media_bytes + data.len() > limit {
            return false;
        }
        waiting.media_bytes += data.len();
        waiting.media.push_back((kind, data));
        self.ready.notify_one();
        true
    }

    pub fn bulk(&self, kind: u8, data: Vec<u8>) {
        self.waiting.lock().unwrap().bulk.push_back((kind, data));
        self.ready.notify_one();
    }

    fn take(&self) -> Option<Frame> {
        let mut waiting = self.waiting.lock().unwrap();
        if let Some(frame) = waiting.control.pop_front() {
            return Some(frame);
        }
        if let Some(frame) = waiting.media.pop_front() {
            waiting.media_bytes -= frame.1.len();
            return Some(frame);
        }
        waiting.bulk.pop_front()
    }

    pub async fn next(&self) -> Frame {
        loop {
            if let Some(frame) = self.take() {
                return frame;
            }
            self.ready.notified().await;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::wire::frames::{BUTTON, CHUNK, VIDEO};

    #[tokio::test]
    async fn control_first_and_motions_merge() {
        let queue = Queue::default();
        queue.bulk(CHUNK, vec![1]);
        assert!(queue.media(VIDEO, vec![0; 100], 50));
        assert!(!queue.media(VIDEO, vec![0; 100], 50));
        queue.control(MOTION, frames::motion(1.0, 2.0));
        queue.control(MOTION, frames::motion(3.0, 4.0));
        queue.control(BUTTON, frames::code(272, true));
        queue.control(MOTION, frames::motion(5.0, 6.0));
        assert_eq!(queue.next().await, (MOTION, frames::motion(4.0, 6.0)));
        let mut order = vec![];
        for _ in 0..4 {
            order.push(queue.next().await.0);
        }
        // O clique fica entre os dois movimentos.
        assert_eq!(order, [BUTTON, MOTION, VIDEO, CHUNK]);
    }
}
