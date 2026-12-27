//! O que o rato e o teclado fazem: sair daqui, andar de nó em nó e voltar.
use std::collections::BTreeMap;

use super::speed::factor;
use super::targets::Target;
use super::{Away, Pilot, cells};

/// O destino escolhido, já sem a referência à lista de nós.
struct Place {
    node: String,
    screen: Option<u8>,
    size: (f64, f64),
}

impl Place {
    fn of(target: &Target) -> Place {
        Place { node: target.peer.node.id.clone(), screen: target.screen, size: target.size }
    }
}
use crate::hub::Peer;
use crate::input::Input;
use crate::input::edge::{Area, Visit};
use crate::input::grid::{self, Cell, HOME};
use crate::input::keys;
use crate::phone::Gain;
use crate::wire::frames::{self, BUTTON, ENTER, KEY, LEAVE, MOTION, SCROLL, Side};

/// Num celular o cursor calculado é aproximado: sai dele só com um empurrão.
const PHONE_PUSH: f64 = 80.0;

impl Pilot {
    pub fn handle(&mut self, input: Input, peers: &mut BTreeMap<String, Peer>) {
        if let Input::Activated { side, x, y } = input {
            return self.leave_home(side, x, y, peers);
        }
        if let Input::Motion(dx, dy) = input {
            return self.travel(dx, dy, peers);
        }
        let Some(peer) = self.away.as_ref().and_then(|away| peers.get_mut(&away.node)) else { return };
        match input {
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
            Input::Motion(..) | Input::Activated { .. } | Input::Screen(_) | Input::Problem(_) => {}
        }
    }

    /// O monitor daqui onde está o ponto (ou o mais perto dele).
    fn screen_at(&self, x: f64, y: f64) -> (Cell, Area) {
        let away = |area: &Area| (area.x - x).max(x - area.x - area.width).max(0.0) + (area.y - y).max(y - area.y - area.height).max(0.0);
        let screens = self.screens();
        screens.into_iter().min_by(|a, b| away(&a.1).total_cmp(&away(&b.1))).unwrap_or((HOME, Area { x: 0.0, y: 0.0, width: 1.0, height: 1.0 }))
    }

    fn leave_home(&mut self, side: Side, x: f64, y: f64, peers: &mut BTreeMap<String, Peer>) {
        let (from, area) = self.screen_at(x, y);
        let at = area.along(side, x, y);
        let back = area.inside(side, at);
        let found = cells(peers);
        let chosen = grid::step(found.keys().copied(), from, side, at).map(|(cell, entry)| (cell, entry, Place::of(&found[&cell])));
        match chosen.filter(|_| !self.suspended) {
            Some((cell, entry, place)) => self.visit(peers, place, cell, side, entry, back),
            None => self.release(Some(back)),
        }
    }

    /// Entra num nó pela borda virada para onde se vinha.
    fn visit(&mut self, peers: &mut BTreeMap<String, Peer>, place: Place, cell: Cell, side: Side, at: f64, from: (f64, f64)) {
        let Some(peer) = peers.get_mut(&place.node) else { return };
        let phone = peer.phone.is_some();
        let door = side.opposite();
        peer.drive(ENTER, frames::enter(door, (at * 65535.0) as u16, place.screen));
        let visit = Visit::enter(door, place.size.0, place.size.1, at, if phone { PHONE_PUSH } else { 0.0 });
        self.away = Some(Away { node: place.node, cell, screen: place.screen, visit, gain: phone.then(Gain::new), from });
    }

    fn travel(&mut self, dx: f32, dy: f32, peers: &mut BTreeMap<String, Peer>) {
        let Some(away) = &mut self.away else { return };
        let speed = peers.get(&away.node).map_or(1.0, |peer| factor(peer.node.pointer_speed, away.gain.is_some()));
        let (dx, dy) = (dx * speed, dy * speed);
        let (x, y) = (f64::from(dx), f64::from(dy));
        let (x, y) = away.gain.as_mut().map_or((x, y), |gain| gain.apply(x, y));
        let before = away.visit.position();
        let out = away.visit.step(x, y);
        // Num monitor separado o movimento pára na borda: o vizinho do sistema não conta.
        let (dx, dy) = match away.screen {
            Some(_) => ((away.visit.position().0 - before.0) as f32, (away.visit.position().1 - before.1) as f32),
            None => (dx, dy),
        };
        let (node, cell) = (away.node.clone(), away.cell);
        let screens = self.screens();
        // A arrastar, a borda não conta: largava-se a meio.
        let next = out.filter(|_| !self.held.buttons()).and_then(|(side, at)| {
            let found = cells(peers);
            let all = found.keys().copied().chain(screens.iter().map(|screen| screen.0));
            let (there, entry) = grid::step(all, cell, side, at)?;
            let home = screens.iter().find(|screen| screen.0 == there).map(|screen| screen.1);
            Some((side, entry, there, home, found.get(&there).map(Place::of)))
        });
        let Some(peer) = peers.get_mut(&node) else { return };
        match next {
            Some((side, at, _, Some(area), _)) => self.come_home(peer, Some(area.inside(side.opposite(), at))),
            Some((side, at, there, None, Some(place))) => {
                peer.drive(LEAVE, vec![]);
                self.held.release();
                let from = self.away.as_ref().map(|away| away.from).unwrap_or_default();
                self.visit(peers, place, there, side, at, from);
            }
            _ => peer.drive(MOTION, frames::motion(dx, dy)),
        }
    }

    /// Volta a este computador, em `at` ou onde se tinha saído.
    pub(super) fn come_home(&mut self, peer: &mut Peer, at: Option<(f64, f64)>) {
        peer.drive(LEAVE, vec![]);
        let Some(away) = self.away.take() else { return };
        self.release(Some(at.unwrap_or(away.from)));
    }
}
