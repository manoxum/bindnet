use std::collections::BTreeMap;

use tokio::sync::mpsc::UnboundedSender;

mod speed;
mod targets;
mod travel;

use targets::cells;

use super::Peer;
use crate::input::Grab;
use crate::input::edge::{Area, Visit};
use crate::input::grid::Cell;
use crate::input::held::Held;
use crate::phone::Gain;
use crate::wire::frames::Side;

const SIDES: [Side; 4] = [Side::Left, Side::Right, Side::Top, Side::Bottom];

/// Leva o rato e o teclado deste computador pelos nós da grelha à volta dele.
pub struct Pilot {
    pub area: Option<Area>,
    /// Monitores daqui e a sua célula; vazio quando contam como um só.
    pub home: Vec<(Cell, Area)>,
    grab: UnboundedSender<Grab>,
    edges: Vec<Side>,
    suspended: bool,
    held: Held,
    away: Option<Away>,
}

/// O cursor está noutro nó.
struct Away {
    node: String,
    cell: Cell,
    screen: Option<u8>,
    visit: Visit,
    gain: Option<Gain>,
    /// Por onde se saiu, para voltar se a ligação cair.
    from: (f64, f64),
}

impl Pilot {
    pub fn new(grab: UnboundedSender<Grab>) -> Pilot {
        Pilot { area: None, home: vec![], grab, edges: vec![], suspended: false, held: Held::default(), away: None }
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
        let edges: Vec<Side> = SIDES.into_iter().filter(|side| may_grab && self.reaches(peers, *side)).collect();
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
}
