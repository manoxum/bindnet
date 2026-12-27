use std::collections::HashMap;
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use tokio::sync::mpsc::UnboundedSender;
use tokio::task::AbortHandle;
use tokio::time::Instant;

use super::{Event, files};
use crate::bulk::{Receiver, Sender};
use crate::input::held::Held;
use crate::ipc::Node;
use crate::link::Set;
use crate::net::dialer::{self, Places};
use crate::phone::Phone;
use crate::screen::viewer;
use crate::wire::messages::Greeting;

/// Sem gestos durante este tempo, quem não anunciou a entrada deixou de controlar.
const STILL_CONTROLLING: Duration = Duration::from_secs(3);

/// Tarefa que acaba quando se larga.
pub struct Task(AbortHandle);

impl Task {
    pub fn spawn(work: impl Future<Output = ()> + Send + 'static) -> Task {
        Task(tokio::spawn(work).abort_handle())
    }
}

impl Drop for Task {
    fn drop(&mut self) {
        self.0.abort();
    }
}

/// Um nó com acordo válido e tudo o que está a acontecer com ele.
pub struct Peer {
    pub node: Node,
    pub links: Arc<Set>,
    pub sender: Arc<Sender>,
    pub receiver: Arc<Receiver>,
    pub sending: HashMap<String, Task>,
    pub greeting: Option<Greeting>,
    pub phone: Option<Phone>,
    pub phone_screen: Option<(u32, u32)>,
    /// O que está premido no celular por ordem deste computador.
    pub phone_held: Held,
    /// O que ele tem premido neste computador.
    pub held: Held,
    pub entered: bool,
    pub last_gesture: Option<Instant>,
    /// Aqui clicou-se «Usar como monitor extra»: vale enquanto ele não se desligar.
    pub offered: bool,
    /// O pedido ainda não lhe chegou (o app está a abrir).
    pub unsent: bool,
    /// Ecrã deste computador a ser mostrado a ele.
    pub showing: Option<Task>,
    /// O que se lhe mostra é um monitor extra: enquanto for, a borda não o controla.
    pub monitor: bool,
    /// Janela aberta aqui com o ecrã dele.
    pub window: Option<(u64, viewer::Screen)>,
    pub recording: Option<Task>,
    pub clipboard: String,
    pub asked_clipboard: Option<Instant>,
    pub greeted: Vec<u8>,
    places: Arc<Mutex<Places>>,
    _dialer: Task,
}

impl Peer {
    pub fn new(node: Node, dir: &Path, events: &UnboundedSender<Event>) -> Option<Peer> {
        let secret = node.secret()?;
        let links = Set::new(node.issuer);
        let places = Arc::new(Mutex::new(Places { hosts: node.hosts.clone(), bluetooth: String::new() }));
        let events = events.clone();
        let connected = move |link| drop(events.send(Event::Connected(Box::new(link))));
        let dialer = Task::spawn(dialer::keep(secret, places.clone(), links.clone(), connected));
        Some(Peer {
            sender: Arc::new(Sender::new(links.clone())),
            receiver: Arc::new(files::receiver(&node, dir, links.clone())),
            node,
            links,
            sending: HashMap::new(),
            greeting: None,
            phone: None,
            phone_screen: None,
            phone_held: Held::default(),
            held: Held::default(),
            entered: false,
            last_gesture: None,
            offered: false,
            unsent: false,
            showing: None,
            monitor: false,
            window: None,
            recording: None,
            clipboard: String::new(),
            asked_clipboard: None,
            greeted: vec![],
            places,
            _dialer: dialer,
        })
    }

    pub fn update(&mut self, node: Node) {
        // A sessão de ecrã externo acabou: o monitor acaba com ela.
        if self.node.shows_mine() && !node.shows_mine() {
            self.offered = false;
            if std::mem::take(&mut self.monitor) {
                self.showing = None;
            }
        }
        self.node = node;
        self.find();
    }

    /// Junta os endereços que ele anuncia aos do emparelhamento.
    pub fn find(&self) {
        let mut places = self.places.lock().unwrap();
        places.hosts.clone_from(&self.node.hosts);
        if let Some(greeting) = &self.greeting {
            places.hosts.extend(greeting.addresses.iter().filter(|address| !self.node.hosts.contains(address)).take(16).cloned());
            places.bluetooth.clone_from(&greeting.bluetooth);
        }
    }

    pub fn connected(&self) -> bool {
        self.greeting.is_some() && !self.links.links().is_empty()
    }

    /// Tamanho do ecrã dele, se este computador o pode controlar agora.
    pub fn reachable(&self) -> Option<(f64, f64)> {
        if !self.node.is_mine_to_control() {
            return None;
        }
        let (width, height) = match (self.node.mobile, &self.greeting) {
            (true, _) => self.phone_screen?,
            (false, Some(greeting)) if greeting.accepts && self.connected() => (greeting.width, greeting.height),
            _ => return None,
        };
        (width > 0 && height > 0).then(|| (width.into(), height.into()))
    }

    pub fn is_my_monitor(&self) -> bool {
        self.monitor && self.showing.is_some()
    }

    pub fn is_controlling_me(&self) -> bool {
        self.entered || !self.held.is_empty() || self.last_gesture.is_some_and(|at| at.elapsed() < STILL_CONTROLLING)
    }

    /// Envia um gesto deste computador para ele.
    pub fn drive(&mut self, kind: u8, data: Vec<u8>) {
        match &self.phone {
            Some(phone) => self.phone_held.read(kind, &data).into_iter().for_each(|act| drop(phone.acts.send(act))),
            None => drop(self.links.send(kind, data)),
        }
    }
}

impl Drop for Peer {
    fn drop(&mut self) {
        self.links.close();
    }
}
