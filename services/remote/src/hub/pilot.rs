use std::collections::BTreeMap;

use tokio::sync::mpsc::UnboundedSender;

use super::Peer;
use crate::input::edge::{Area, Slot, Visit};
use crate::input::held::Held;
use crate::input::{Grab, Input, keys};
use crate::phone::Gain;
use crate::wire::frames::{self, BUTTON, ENTER, KEY, LEAVE, MOTION, SCROLL, Side};

const SIDES: [Side; 4] = [Side::Left, Side::Right, Side::Top, Side::Bottom];
/// Num celular o cursor calculado é aproximado: volta só com um empurrão.
const PHONE_PUSH: f64 = 80.0;

/// Leva o rato e o teclado deste computador para o nó atrás de cada borda.
pub struct Pilot {
    pub area: Option<Area>,
    grab: UnboundedSender<Grab>,
    edges: Vec<Side>,
    suspended: bool,
    held: Held,
    away: Option<Away>,
}

/// O cursor está noutro nó.
struct Away {
    node: String,
    slot: Slot,
    visit: Visit,
    gain: Option<Gain>,
    /// Por onde se saiu, para voltar se a ligação cair.
    from: (f64, f64),
}

/// Nós atrás de uma borda, por ordem. Os desligados guardam o lugar.
fn neighbours(peers: &BTreeMap<String, Peer>, side: Side) -> Vec<&Peer> {
    let here = |peer: &&Peer| peer.node.enabled && peer.node.is_mine_to_control() && !peer.is_my_monitor() && Side::from_name(&peer.node.side) == Some(side);
    let mut found: Vec<&Peer> = peers.values().filter(here).collect();
    found.sort_by_key(|peer| (peer.node.position, peer.node.name.clone(), peer.node.id.clone()));
    found
}

impl Pilot {
    pub fn new(grab: UnboundedSender<Grab>) -> Pilot {
        Pilot { area: None, grab, edges: vec![], suspended: false, held: Held::default(), away: None }
    }

    pub fn target(&self) -> Option<String> {
        self.away.as_ref().map(|away| away.node.clone())
    }

    pub fn arrange(&mut self, peers: &mut BTreeMap<String, Peer>, may_grab: bool) {
        if let Some(node) = self.target() {
            match peers.get_mut(&node) {
                Some(peer) if peer.node.enabled && peer.reachable().is_some() && !peer.is_my_monitor() => {}
                Some(peer) => self.come_home(peer, None),
                None => self.forget(&node),
            }
        }
        let edges: Vec<Side> = SIDES.into_iter().filter(|side| may_grab && neighbours(peers, *side).iter().any(|peer| peer.reachable().is_some())).collect();
        if edges != self.edges {
            eprintln!("bordas que levam o rato: {edges:?}");
            self.edges.clone_from(&edges);
            let _ = self.grab.send(Grab::Edges(edges));
        }
    }

    pub fn suspend(&mut self, on: bool) {
        if on != self.suspended {
            self.suspended = on;
            let _ = self.grab.send(Grab::Suspend(on));
        }
    }

    /// O nó deixou de estar disponível: o rato volta a este computador.
    pub fn forget(&mut self, node: &str) {
        if self.away.as_ref().is_some_and(|away| away.node == node)
            && let Some(away) = self.away.take()
        {
            self.release(Some(away.from));
        }
    }

    fn release(&mut self, at: Option<(f64, f64)>) {
        self.held.release();
        let _ = self.grab.send(Grab::Release(at));
    }

    pub fn handle(&mut self, input: Input, peers: &mut BTreeMap<String, Peer>) {
        if let Input::Activated { side, x, y } = input {
            return self.leave_home(side, x, y, peers);
        }
        let Some(peer) = self.away.as_ref().and_then(|away| peers.get_mut(&away.node)) else { return };
        match input {
            Input::Motion(dx, dy) => self.travel(dx, dy, peer),
            Input::Button(code, down) => {
                self.held.set(code, down);
                peer.drive(BUTTON, frames::code(code, down));
            }
            Input::Scroll(dx, dy) => peer.drive(SCROLL, frames::scroll(dx, dy)),
            Input::Key(code, down) => {
                let escape =
                    code == keys::HOME && self.held.contains(&[keys::LEFT_CTRL, keys::RIGHT_CTRL]) && self.held.contains(&[keys::LEFT_ALT, keys::RIGHT_ALT]);
                if escape && down {
                    return self.come_home(peer, None);
                }
                // A repetição é feita do outro lado, enquanto a tecla estiver premida.
                if down && self.held.contains(&[code]) {
                    return;
                }
                self.held.set(code, down);
                peer.drive(KEY, frames::code(code, down));
            }
            Input::Deactivated => {
                peer.drive(LEAVE, vec![]);
                self.held.release();
                self.away = None;
            }
            Input::Activated { .. } | Input::Screen(_) | Input::Problem(_) => {}
        }
    }

    fn leave_home(&mut self, side: Side, x: f64, y: f64, peers: &mut BTreeMap<String, Peer>) {
        let area = self.area.unwrap_or(Area { x: 0.0, y: 0.0, width: 1920.0, height: 1080.0 });
        let (slot, at) = Slot::at(&area, side, neighbours(peers, side).len().max(1), x, y);
        let chosen = neighbours(peers, side).get(slot.index).and_then(|peer| Some((peer.node.id.clone(), peer.reachable()?)));
        let Some((node, (width, height))) = chosen.filter(|_| !self.suspended) else {
            return self.release(Some(slot.back(&area, at)));
        };
        let Some(peer) = peers.get_mut(&node) else { return };
        let phone = peer.phone.is_some();
        let door = side.opposite();
        peer.drive(ENTER, frames::enter(door, (at * 65535.0) as u16));
        self.away = Some(Away {
            node,
            visit: Visit::enter(door, width, height, at, if phone { PHONE_PUSH } else { 0.0 }),
            gain: phone.then(Gain::new),
            from: slot.back(&area, at),
            slot,
        });
    }

    fn travel(&mut self, dx: f32, dy: f32, peer: &mut Peer) {
        let Some(away) = &mut self.away else { return };
        let (x, y) = (f64::from(dx), f64::from(dy));
        let (x, y) = away.gain.as_mut().map_or((x, y), |gain| gain.apply(x, y));
        let back = away.visit.step(x, y);
        // A arrastar, a borda não conta: largava-se a meio.
        match back.filter(|_| !self.held.buttons()) {
            Some(at) => self.come_home(peer, Some(at)),
            None => peer.drive(MOTION, frames::motion(dx, dy)),
        }
    }

    /// `at`: posição na borda por onde voltou; sem ela volta ao ponto de partida.
    fn come_home(&mut self, peer: &mut Peer, at: Option<f64>) {
        peer.drive(LEAVE, vec![]);
        let Some(away) = self.away.take() else { return };
        let point = match (at, self.area) {
            (Some(at), Some(area)) => away.slot.back(&area, at),
            _ => away.from,
        };
        self.release(Some(point));
    }
}
