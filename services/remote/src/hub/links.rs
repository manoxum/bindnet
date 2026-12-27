use std::sync::Arc;

use tokio::sync::mpsc::UnboundedSender;
use tokio::sync::watch;

use super::{Event, Hub, Peer};
use crate::input::Host;
use crate::link::Link;
use crate::net::{Connected, interfaces};
use crate::wire::frames::{ACK, ANSWER, CHUNK, END, HELLO, LEAVE, OFFER, SHOW_MONITOR};
use crate::wire::messages::Monitor;
use crate::wire::messages::{Greeting, encode};

impl Hub {
    /// Um canal novo, já autenticado.
    pub fn connect(&mut self, new: Connected) {
        let Some(peer) = self.peers.values_mut().find(|peer| peer.node.secret().is_some_and(|secret| secret.id == new.node)) else { return };
        let link = Link::new(new.medium, new.path, new.remote, new.dialed);
        if !peer.links.add(link.clone()) {
            return;
        }
        let greeting = greeting(&self.name, self.size, &self.monitors, &self.bluetooth, peer, self.ready);
        link.send(HELLO, encode(&greeting));
        let (node, events) = (peer.node.id.clone(), self.events.clone());
        let (sender, receiver, of) = (peer.sender.clone(), peer.receiver.clone(), link.clone());
        tokio::spawn(async move {
            let name = node.clone();
            // Os ficheiros não passam pela fila dos gestos.
            let receive = |kind, data: Vec<u8>| match kind {
                ANSWER | ACK => sender.receive(kind, &data),
                OFFER | CHUNK => receiver.receive(&of, kind, &data),
                END => {
                    sender.receive(kind, &data);
                    receiver.receive(&of, kind, &data);
                }
                _ => drop(events.send(Event::Frame { node: name.clone(), kind, data })),
            };
            link.run(new.reader, new.writer, receive).await;
            let _ = events.send(Event::Closed(node));
        });
    }

    pub fn closed(&mut self, node: &str) {
        if self.peers.get(node).is_some_and(|peer| peer.links.links().is_empty()) {
            self.lose(node);
        }
        self.arrange();
    }

    /// Ficou sem ligação, ou o acordo acabou: nada pode ficar premido nem à vista.
    pub fn lose(&mut self, node: &str) {
        let Some(peer) = self.peers.get_mut(node) else { return };
        if peer.phone.is_none() {
            self.pilot.forget(node);
        }
        peer.held.release().into_iter().for_each(|act| drop(self.acts.send(act)));
        (peer.entered, peer.last_gesture, peer.showing, peer.greeting) = (false, None, None, None);
        peer.offered = false;
        peer.greeted.clear();
        peer.links.watch(false);
        if peer.phone.is_none() {
            peer.window = None;
        }
    }

    /// Conta aos outros o que mudou neste computador.
    pub fn greet(&mut self) {
        for peer in self.peers.values_mut().filter(|peer| peer.connected()) {
            let hello = encode(&greeting(&self.name, self.size, &self.monitors, &self.bluetooth, peer, self.ready));
            if hello != peer.greeted {
                peer.links.send(HELLO, hello.clone());
                peer.greeted = hello;
            }
        }
    }

    pub fn greeted(&mut self, node: &str, data: &[u8]) {
        let (Some(peer), Ok(greeting)) = (self.peers.get_mut(node), serde_json::from_slice(data)) else { return };
        peer.greeting = Some(greeting);
        peer.find();
        if std::mem::take(&mut peer.unsent) {
            peer.links.send(SHOW_MONITOR, vec![]);
        }
        self.arrange();
    }

    /// Abre a sessão do sistema só quando há quem a possa usar; da primeira vez abre logo
    /// que há acordo, para a pergunta aparecer a quem acabou de aceitar.
    pub fn wish_host(&mut self) {
        let mut guests = self.peers.values().filter(|peer| peer.node.controls_me()).peekable();
        let any = guests.peek().is_some();
        let (mut screen, mut connected) = (false, false);
        for peer in guests {
            screen |= peer.node.screen;
            connected |= peer.connected();
        }
        let wish = (any && (connected || !self.host.allowed(screen))).then_some(screen);
        self.wanted.send_if_modified(|now| std::mem::replace(now, wish) != wish);
    }

    /// Larga o que o nó tem premido aqui.
    pub fn let_go(&mut self, node: &str) {
        if let Some(peer) = self.peers.get_mut(node) {
            peer.entered = false;
            peer.last_gesture = None;
            peer.held.read(LEAVE, &[]).into_iter().for_each(|act| drop(self.acts.send(act)));
        }
        self.pilot.suspend(self.peers.values().any(Peer::is_controlling_me));
    }
}

fn greeting(name: &str, size: (u32, u32), monitors: &[Monitor], bluetooth: &str, peer: &Peer, ready: bool) -> Greeting {
    Greeting {
        name: name.into(),
        os: std::env::consts::OS.into(),
        width: size.0,
        height: size.1,
        accepts: peer.node.controls_me() && ready,
        addresses: interfaces::addresses(),
        bluetooth: bluetooth.into(),
        screens: if monitors.len() > 1 { monitors.to_vec() } else { vec![] },
    }
}

/// Uma recusa só volta a ser perguntada quando o que é preciso mudar.
pub async fn keep_host_open(host: Arc<Host>, mut wishes: watch::Receiver<Option<bool>>, events: UnboundedSender<Event>) {
    loop {
        let wish = *wishes.borrow_and_update();
        let (ready, problem) = match wish {
            None => {
                host.close().await;
                (false, String::new())
            }
            Some(screen) => match host.open(screen).await {
                Ok(()) => (true, String::new()),
                Err(problem) => (false, format!("Este computador não pode ser controlado: {problem:#}")),
            },
        };
        if events.send(Event::Host { ready, problem }).is_err() || wishes.changed().await.is_err() {
            return;
        }
    }
}
