//! O centro do agente: uma só fila de acontecimentos decide quem controla quem.
mod events;
mod files;
mod guest;
mod links;
mod peer;
mod phones;
mod pilot;
mod status;
#[cfg(test)]
mod tests;
mod windows;

use std::collections::BTreeMap;
use std::path::PathBuf;
use std::sync::Arc;

use tokio::sync::mpsc::{UnboundedSender, unbounded_channel};
use tokio::sync::watch;
use tokio::time::Instant;

use crate::input::{self, Act, Grab, Host, Input};
use crate::ipc::{Config, Status};
use crate::net::listener::{self, Secrets};
use crate::phone::{Device, adb};
use crate::screen::viewer::Viewer;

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
    /// Liga o centro ao rato, ao teclado e às redes deste computador.
    pub async fn start(first: Config, events: UnboundedSender<Event>) -> anyhow::Result<Hub> {
        let host = Arc::new(Host::new(first.dir.clone()));
        let (acts, waiting) = unbounded_channel();
        tokio::spawn(input::inject(host.clone(), waiting, events::forward(&events, host_event)));
        let (grab, requests) = unbounded_channel::<Grab>();
        // Os eventos do sistema não podem mudar de fio.
        tokio::task::spawn_local(input::capture(requests, events::forward(&events, Event::Input)));
        let (wanted, wishes) = watch::channel(None);
        tokio::spawn(links::keep_host_open(host.clone(), wishes, events.clone()));
        let viewer = Viewer::start(events::forward(&events, Event::Viewer)).await?;
        let mut hub = Hub::assemble(&first, events, System { host, acts, grab, wanted }, viewer);
        hub.size = input::screen_size().await.unwrap_or_default();
        hub.listen().await;
        hub.configure(first);
        Ok(hub)
    }

    fn assemble(first: &Config, events: UnboundedSender<Event>, system: System, viewer: Viewer) -> Hub {
        Hub {
            events,
            name: first.name.clone(),
            dir: first.dir.clone(),
            peers: BTreeMap::new(),
            secrets: Secrets::default(),
            host: system.host,
            acts: system.acts,
            wanted: system.wanted,
            pilot: Pilot::new(system.grab),
            viewer,
            devices: vec![],
            watching_adb: false,
            pending_monitor: None,
            size: (0, 0),
            ready: false,
            bluetooth: String::new(),
            problems: Problems::default(),
            told: Status::default(),
            told_at: Instant::now(),
        }
    }

    async fn listen(&mut self) {
        let events = self.events.clone();
        let connected = move |link| drop(events.send(Event::Connected(Box::new(link))));
        match listener::bind() {
            Ok(socket) => drop(tokio::spawn(listener::serve(socket, self.secrets.clone(), connected.clone()))),
            Err(problem) => self.problems.network = format!("Os outros nós não conseguem ligar-se a este: {problem:#}"),
        }
        #[cfg(target_os = "linux")]
        {
            self.bluetooth = crate::net::bluetooth::own_address().await;
            tokio::spawn(crate::net::bluetooth::serve(self.secrets.clone(), connected));
        }
    }

    /// Aplica a lista de acordos válidos; o que saiu dela acaba já.
    pub fn configure(&mut self, config: Config) {
        self.name = config.name;
        let kept = |id: &str, key: &str| config.nodes.iter().any(|node| node.id == id && node.key == key);
        let gone: Vec<String> = self.peers.iter().filter(|(id, peer)| !kept(id, &peer.node.key)).map(|(id, _)| id.clone()).collect();
        for id in gone {
            self.lose(&id);
            self.peers.remove(&id);
        }
        *self.secrets.lock().unwrap() = config.nodes.iter().filter_map(|node| node.secret()).collect();
        let mut to_show = vec![];
        for node in config.nodes {
            match self.peers.get_mut(&node.id) {
                Some(peer) => {
                    if node.view > peer.node.view {
                        to_show.push(node.id.clone());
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
        if let Some(node) = self.pending_monitor.take() {
            self.offer_monitor(&node);
        }
        if !self.watching_adb && self.peers.values().any(|peer| peer.node.mobile && peer.node.is_mine_to_control()) {
            self.watching_adb = true;
            tokio::spawn(adb::watch(events::forward(&self.events, Event::Devices)));
        }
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

fn host_event(input: Input) -> Event {
    let problem = if let Input::Problem(text) = input { text } else { String::new() };
    Event::Host { ready: problem.is_empty(), problem }
}
