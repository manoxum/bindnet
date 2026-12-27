use std::time::Duration;

use tokio::time::Instant;

use super::{Event, Hub};
use crate::clipboard;
use crate::screen;
use crate::wire::frames::{
    AUDIO, CLIPBOARD, CLIPBOARD_REQUEST, ENTER, HELD, HELLO, LEAVE, MOTION, POINTER, SHOW_MONITOR, TEXT, VIDEO, VIEW, VIEW_INFO, VIEW_STOP,
};
use crate::wire::frames::{BUTTON, KEY, MAX_CLIPBOARD, SCROLL, Side};
use crate::wire::messages::{ViewInfo, ViewRequest, encode};

/// Só se aceita texto que se pediu há pouco.
const ASKED: Duration = Duration::from_secs(5);

impl Hub {
    /// O que chega de outro nó. O acordo decide o que vale.
    pub fn frame(&mut self, node: &str, kind: u8, data: Vec<u8>) {
        let Some(peer) = self.peers.get_mut(node) else { return };
        match kind {
            HELLO => self.greeted(node, &data),
            LEAVE => self.let_go(node),
            ENTER | MOTION | POINTER | BUTTON | KEY | SCROLL | TEXT | HELD if peer.node.controls_me() => {
                // Mudar de canal não é um gesto.
                if kind != HELD {
                    peer.last_gesture = Some(Instant::now());
                    peer.links.used();
                    self.pilot.suspend(true);
                }
                peer.entered |= kind == ENTER;
                peer.held.read(kind, &data).into_iter().for_each(|act| drop(self.acts.send(act)));
            }
            CLIPBOARD_REQUEST if peer.node.controls_me() => self.copy_to(node),
            CLIPBOARD => self.paste(node, data),
            VIEW => self.share_with(node, &data),
            SHOW_MONITOR => self.show_monitor(node),
            VIEW_STOP => {
                eprintln!("o nó deixou de pedir a imagem");
                peer.showing = None;
                peer.links.watch(peer.window.is_some());
                self.arrange();
            }
            VIEW_INFO | VIDEO | AUDIO => {
                if let Some((_, window)) = &peer.window {
                    window.send(kind, &data);
                }
            }
            _ => {}
        }
    }

    fn share_with(&mut self, node: &str, data: &[u8]) {
        let (Some(peer), Ok(request)) = (self.peers.get_mut(node), serde_json::from_slice(data)) else { return };
        let request: ViewRequest = request;
        // Ver o ecrã principal exige o controle; o monitor extra vale pela sessão de ecrã
        // externo ou pelo clique daqui.
        let agreed = peer.node.controls_me() && peer.node.screen;
        if !(agreed || request.extend && (peer.offered || peer.node.shows_mine())) {
            let error = if request.extend {
                "No computador, abra Ecrãs e escolha «Usar» em Monitor extra.".into()
            } else {
                "O acordo de controle não inclui ver o ecrã.".into()
            };
            peer.links.send(VIEW_INFO, encode(&ViewInfo { error, ..ViewInfo::default() }));
            return;
        }
        peer.links.watch(true);
        // Largar a anterior primeiro: cada pedido começa por uma imagem inteira.
        peer.showing = None;
        peer.monitor = request.extend;
        eprintln!("imagem pedida por um nó; monitor extra: {}", request.extend);
        peer.showing = Some(super::peer::Task::spawn(screen::stream(self.host.clone(), request, Side::from_name(&peer.node.monitor_side), peer.links.clone())));
        // A borda deixa de levar o rato a um nó que passou a ser monitor.
        self.arrange();
    }

    /// Lê o que está copiado aqui e oferece-o a um nó, se for novo para ele.
    pub fn copy_to(&self, node: &str) {
        let (node, events) = (node.to_string(), self.events.clone());
        tokio::spawn(async move {
            if let Some(text) = clipboard::read().await {
                let _ = events.send(Event::Copied { node, text });
            }
        });
    }

    pub fn offer_clipboard(&mut self, node: &str, text: String) {
        if let Some(peer) = self.peers.get_mut(node)
            // Entre computadores não se repõe o que já lá está; num celular foi a pessoa que pediu.
            && (peer.node.mobile || peer.clipboard != text)
        {
            peer.links.send(CLIPBOARD, text.clone().into_bytes());
            peer.clipboard = text;
        }
    }

    fn paste(&mut self, node: &str, data: Vec<u8>) {
        let Some(peer) = self.peers.get_mut(node) else { return };
        let asked = peer.asked_clipboard.take().is_some_and(|at| at.elapsed() < ASKED);
        let Ok(text) = String::from_utf8(data) else { return };
        if (peer.node.controls_me() || asked) && text.len() <= MAX_CLIPBOARD && text != peer.clipboard {
            peer.clipboard.clone_from(&text);
            tokio::spawn(async move { clipboard::write(&text).await });
        }
    }

    pub fn request_clipboard(&mut self, node: &str) {
        if let Some(peer) = self.peers.get_mut(node)
            && peer.node.clipboard
            && peer.phone.is_none()
        {
            peer.asked_clipboard = Some(Instant::now());
            peer.links.send(CLIPBOARD_REQUEST, vec![]);
        }
    }

    /// O cursor passou de um nó para outro (ou para este computador).
    pub fn crossed(&mut self, before: Option<String>, now: Option<String>) {
        if let Some(node) = before {
            self.request_clipboard(&node);
        }
        if let Some(node) = now
            && self.peers.get(&node).is_some_and(|peer| peer.node.clipboard && peer.phone.is_none())
        {
            self.copy_to(&node);
        }
        self.tell(false);
    }
}
