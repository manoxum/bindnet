use std::collections::BTreeSet;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use tokio::time::Instant;

use super::Link;
use crate::wire::frames::{self, BUTTON, ENTER, HELD, KEY, LEAVE, MOTION, POINTER, SCROLL, TEXT};

/// Depois da última tecla ou movimento, o canal continua reservado este tempo.
const BUSY: Duration = Duration::from_millis(1500);

/// Por onde vai o próximo bloco de ficheiro. `shared`: o canal também leva o controle e tem
/// de ficar folgado.
#[derive(Clone)]
pub struct Route {
    pub link: Arc<Link>,
    pub shared: bool,
}

/// Os canais até um nó e para que serve cada um.
pub struct Set {
    issuer: bool,
    state: Mutex<State>,
}

#[derive(Default)]
struct State {
    links: Vec<Arc<Link>>,
    control: Option<Arc<Link>>,
    held: BTreeSet<u16>,
    last_use: Option<Instant>,
    watching: bool,
}

impl State {
    /// Canais vivos, do mais rápido para o mais lento.
    fn sorted(&self) -> Vec<Arc<Link>> {
        let mut alive: Vec<_> = self.links.iter().filter(|link| link.alive()).cloned().collect();
        alive.sort_by_key(|link| link.rtt());
        alive
    }

    /// Mantém o canal do controle, exceto se caiu ou se outro ganha com folga e não há nada
    /// premido (entre dois canais perdia-se a ordem das teclas).
    fn choose(&mut self) -> Option<Arc<Link>> {
        let best = self.sorted().into_iter().next();
        if let (Some(current), Some(best)) = (&self.control, &best)
            && current.alive()
            && (!self.held.is_empty() || !clearly_faster(best.rtt(), current.rtt()))
        {
            return self.control.clone();
        }
        self.control = best;
        if let Some(link) = &self.control {
            link.send(HELD, frames::codes(self.held.iter().copied()));
        }
        self.control.clone()
    }

    fn busy(&self) -> bool {
        self.watching || self.last_use.is_some_and(|at| at.elapsed() < BUSY)
    }
}

fn clearly_faster(a: Duration, b: Duration) -> bool {
    a + Duration::from_millis(1) <= b && a * 10 < b * 7
}

impl Set {
    pub fn new(issuer: bool) -> Arc<Set> {
        Arc::new(Set { issuer, state: Mutex::default() })
    }

    /// Junta um canal. No mesmo caminho fica só um: os dois lados escolhem o que foi ligado
    /// por quem emitiu o emparelhamento, para não fecharem ambos.
    pub fn add(&self, link: Arc<Link>) -> bool {
        let mut state = self.state.lock().unwrap();
        state.links.retain(|other| other.alive());
        if let Some(at) = state.links.iter().position(|other| other.path == link.path) {
            let preferred = |link: &Link| link.dialed == self.issuer;
            if preferred(&state.links[at]) && !preferred(&link) {
                return false;
            }
            state.links.remove(at).close();
        }
        state.links.push(link);
        true
    }

    pub fn links(&self) -> Vec<Arc<Link>> {
        self.state.lock().unwrap().sorted()
    }

    pub fn close(&self) {
        self.state.lock().unwrap().links.drain(..).for_each(|link| link.close());
    }

    /// Envia pelo canal do controle; `false` se não há nenhum.
    pub fn send(&self, kind: u8, data: Vec<u8>) -> bool {
        let mut state = self.state.lock().unwrap();
        let Some(link) = state.choose() else { return false };
        match kind {
            KEY | BUTTON => {
                match frames::read_code(&data) {
                    Some((code, true)) => drop(state.held.insert(code)),
                    Some((code, false)) => drop(state.held.remove(&code)),
                    None => return false,
                }
                state.last_use = Some(Instant::now());
            }
            LEAVE => state.held.clear(),
            MOTION | POINTER | SCROLL | ENTER | TEXT => state.last_use = Some(Instant::now()),
            _ => {}
        }
        link.send(kind, data);
        true
    }

    /// Chegou controle do outro lado.
    pub fn used(&self) {
        self.state.lock().unwrap().last_use = Some(Instant::now());
    }

    /// Há imagem a passar.
    pub fn watch(&self, on: bool) {
        self.state.lock().unwrap().watching = on;
    }

    pub fn control(&self) -> Option<Arc<Link>> {
        self.state.lock().unwrap().choose()
    }

    pub fn bulk(&self) -> Option<Route> {
        let mut state = self.state.lock().unwrap();
        let control = state.choose()?;
        let mut sorted = state.sorted().into_iter();
        let other = if state.busy() { sorted.find(|link| link.medium.name != control.medium.name) } else { sorted.next() };
        Some(match other {
            Some(link) => Route { link, shared: false },
            None => Route { link: control, shared: true },
        })
    }
}
