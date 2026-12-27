//! O centro do agente: uma só fila de acontecimentos decide quem controla quem.
mod events;
mod files;
mod guest;
mod links;
mod peer;
mod phones;
mod pilot;
mod screens;
mod start;
mod status;
#[cfg(test)]
mod tests;
mod windows;

use std::collections::BTreeMap;
use std::path::PathBuf;
use std::sync::Arc;

use tokio::sync::mpsc::UnboundedSender;
use tokio::sync::watch;
use tokio::time::Instant;

use crate::input::{Act, Grab, Host};
use crate::ipc::{Cells, Config, Status};
use crate::net::listener::Secrets;
use crate::phone::{Device, adb};
use crate::screen::viewer::Viewer;
use crate::wire::messages::Monitor;

pub use events::Event;
use peer::Peer;
use pilot::Pilot;

pub struct Hub {
    pub events: UnboundedSender<Event>,
    name: String,
    dir: PathBuf,
    peers: BTreeMap<String, Peer>,
    secrets: Secrets,
    host: Arc<Host>,
    /// Gestos dos outros para este computador.
    acts: UnboundedSender<Act>,
    /// Que sessão do sistema deve estar aberta: `Some(com ecrã)`.
    wanted: watch::Sender<Option<bool>>,
    pilot: Pilot,
    viewer: Viewer,
    devices: Vec<Device>,
    watching_adb: bool,
    /// Monitor extra pedido antes de o acordo chegar na configuração.
    pending_monitor: Option<String>,
    size: (u32, u32),
    /// Monitores deste computador e a célula que cada um tem na grelha.
    monitors: Vec<Monitor>,
    cells: Cells,
    /// O sistema já deixa que controlem este computador.
    ready: bool,
    bluetooth: String,
    problems: Problems,
    told: Status,
    told_at: Instant,
}

/// Por onde se mexe neste computador.
struct System {
    host: Arc<Host>,
    acts: UnboundedSender<Act>,
    grab: UnboundedSender<Grab>,
    wanted: watch::Sender<Option<bool>>,
}

#[derive(Default)]
struct Problems {
    capture: String,
    host: String,
    network: String,
}

impl Hub {
    /// Aplica a lista de acordos válidos; o que saiu dela acaba já.
    pub fn configure(&mut self, config: Config) {
        self.name = config.name;
        self.cells = config.screens;
        let kept = |id: &str, key: &str| config.nodes.iter().any(|node| node.id == id && node.key == key);
        let gone: Vec<String> = self.peers.iter().filter(|(id, peer)| !kept(id, &peer.node.key)).map(|(id, _)| id.clone()).collect();
        for id in gone {
            self.lose(&id);
            self.peers.remove(&id);
        }
        *self.secrets.lock().unwrap() = config.nodes.iter().filter_map(|node| node.secret()).collect();
        let (mut to_show, mut to_project) = (vec![], vec![]);
        for node in config.nodes {
            match self.peers.get_mut(&node.id) {
                Some(peer) => {
                    if node.view > peer.node.view {
                        to_show.push(node.id.clone());
                    }
                    if node.project > peer.node.project {
                        to_project.push(node.id.clone());
                    }
                    peer.update(node);
                }
                None => {
                    if let Some(peer) = Peer::new(node, &self.dir, &self.events) {
                        self.peers.insert(peer.node.id.clone(), peer);
                    }
                }
            }
        }
        for id in to_show {
            self.show(&id);
        }
        for id in to_project {
            self.offer_monitor(&id);
        }
        if let Some(node) = self.pending_monitor.take() {
            self.offer_monitor(&node);
        }
        if !self.watching_adb && self.peers.values().any(|peer| peer.node.mobile && (peer.node.is_mine_to_control() || peer.node.shows_mine())) {
            self.watching_adb = true;
            tokio::spawn(adb::watch(events::forward(&self.events, Event::Devices)));
        }
        self.lay_out();
        self.arrange();
    }

    /// Depois de qualquer mudança em nós ou canais.
    fn arrange(&mut self) {
        self.attach_phones();
        self.greet();
        self.wish_host();
        // Uma pergunta do sistema de cada vez: a de captar espera pela de ser controlado.
        let asking = self.wanted.borrow().is_some() && !self.ready && self.problems.host.is_empty();
        self.pilot.arrange(&mut self.peers, !asking);
        self.tell(false);
    }

    pub fn tick(&mut self) {
        self.greet();
        self.pilot.suspend(self.peers.values().any(Peer::is_controlling_me));
        self.tell(false);
    }
}
