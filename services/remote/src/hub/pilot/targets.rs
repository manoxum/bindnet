//! O que há em cada célula: um nó inteiro, um dos seus monitores ou um daqui.
use std::collections::BTreeMap;

use super::Pilot;
use crate::hub::Peer;
use crate::input::edge::Area;
use crate::input::grid::{self, Cell, HOME};
use crate::wire::frames::Side;

pub struct Target<'a> {
    pub peer: &'a Peer,
    /// Qual dos monitores que anunciou; sem ele é o conjunto.
    pub screen: Option<u8>,
    pub size: (f64, f64),
}

/// Nós da grelha a que o rato pode ir agora; um desligado salta-se.
pub fn cells(peers: &BTreeMap<String, Peer>) -> BTreeMap<Cell, Target<'_>> {
    let usable = |peer: &&Peer| peer.node.enabled && peer.node.is_mine_to_control() && !peer.is_my_monitor();
    let mut found = BTreeMap::new();
    // Dois na mesma célula: fica o primeiro pela ordem dos identificadores.
    for peer in peers.values().filter(usable) {
        let Some(size) = peer.reachable() else { continue };
        let node = &peer.node;
        let screens = peer.greeting.as_ref().map(|greeting| greeting.screens.as_slice()).unwrap_or_default();
        let mut split = false;
        for (index, monitor) in screens.iter().enumerate().take(u8::MAX.into()) {
            let Some(spot) = node.screens.get(&monitor.name) else { continue };
            let size = (monitor.width.into(), monitor.height.into());
            found.entry((spot.x, spot.y)).or_insert(Target { peer, screen: Some(index as u8), size });
            split = true;
        }
        if !split && let Some(cell) = grid::cell(node.x, node.y, &node.side, node.position) {
            found.entry(cell).or_insert(Target { peer, screen: None, size });
        }
    }
    found
}

impl Pilot {
    /// Os monitores daqui; juntos, são um só na célula do meio.
    pub(super) fn screens(&self) -> Vec<(Cell, Area)> {
        let whole = self.area.unwrap_or(Area { x: 0.0, y: 0.0, width: 1920.0, height: 1080.0 });
        if self.home.is_empty() { vec![(HOME, whole)] } else { self.home.clone() }
    }

    /// Há algum nó a seguir a um monitor daqui, por este lado?
    pub(super) fn reaches(&self, peers: &BTreeMap<String, Peer>, side: Side) -> bool {
        let found = cells(peers);
        self.screens().iter().any(|(cell, _)| grid::next(found.keys().copied(), *cell, side, 0.5).is_some())
    }
}
