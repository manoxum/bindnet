use super::{Hub, peer::Task};
use crate::phone::adb;
use crate::screen::{self, viewer::Event};
use crate::wire::frames::{BUTTON, CLIPBOARD, CLIPBOARD_REQUEST, KEY, LEAVE, POINTER, SCROLL, SHOW_MONITOR, VIEW, VIEW_INFO, VIEW_STOP};
use crate::wire::messages::{ViewInfo, ViewRequest, encode};

impl Hub {
    /// «Ver ecrã» no painel.
    pub fn show(&mut self, node: &str) {
        let Some(peer) = self.peers.get(node).filter(|peer| peer.node.screen && peer.node.is_mine_to_control()) else { return };
        if let Err(problem) = self.viewer.open(node, &peer.node.name, false) {
            self.problems.network = format!("Não foi possível abrir a janela do ecrã: {problem:#}");
        }
    }

    /// O clique é a autorização, seja qual for o sentido do acordo: o nó só vê o monitor novo.
    pub fn offer_monitor(&mut self, node: &str) {
        let Some(peer) = self.peers.get_mut(node) else {
            self.pending_monitor = Some(node.into());
            return;
        };
        peer.offered = true;
        peer.unsent = !peer.connected();
        if !peer.unsent {
            peer.links.send(SHOW_MONITOR, vec![]);
        }
        // Um celular ligado por cabo abre o app sozinho; sem adb, abre-o a pessoa. Com ele já
        // ligado não se abre outra vez: recomeçar o ecrã perdia o pedido.
        let serial = peer.phone.as_ref().map(|phone| phone.serial.clone()).unwrap_or_else(|| peer.node.adb_serial.clone());
        if peer.node.mobile && peer.unsent {
            tokio::spawn(adb::open_monitor(serial));
        }
    }

    /// Outro computador quer que este seja um monitor dele.
    pub fn show_monitor(&mut self, node: &str) {
        let Some(peer) = self.peers.get(node).filter(|peer| peer.window.is_none()) else { return };
        if let Err(problem) = self.viewer.open(node, &peer.node.name, true) {
            self.problems.network = format!("Não foi possível abrir o monitor extra: {problem:#}");
        }
    }

    /// O que vem de uma janela aberta neste computador.
    pub fn window(&mut self, event: Event) {
        match event {
            Event::Opened { node, window, screen } => {
                let Some(peer) = self.peers.get_mut(&node) else { return };
                // Um monitor extra não controla o outro: basta estar ligado.
                if peer.reachable().is_none() && (peer.node.is_mine_to_control() || !peer.connected()) {
                    let error = "O outro nó não está ligado agora. Feche esta janela e volte a tentar.".into();
                    return screen.send(VIEW_INFO, &encode(&ViewInfo { error, ..ViewInfo::default() }));
                }
                peer.links.watch(true);
                peer.window = Some((window, screen));
            }
            Event::Closed { node, window } => {
                let Some(peer) = self.peers.get_mut(&node).filter(|peer| peer.window.as_ref().is_some_and(|(id, _)| *id == window)) else { return };
                (peer.window, peer.recording) = (None, None);
                peer.links.watch(peer.showing.is_some());
                peer.drive(LEAVE, vec![]);
                if peer.phone.is_none() {
                    peer.links.send(VIEW_STOP, vec![]);
                }
            }
            Event::Frame { node, kind, data } => self.window_frame(&node, kind, data),
        }
    }

    fn window_frame(&mut self, node: &str, kind: u8, data: Vec<u8>) {
        // O pedido de imagem passa sempre: quem mostra é que decide.
        let Some(peer) = self.peers.get_mut(node).filter(|peer| peer.window.is_some() && (kind == VIEW || peer.node.is_mine_to_control())) else { return };
        match (kind, &peer.phone) {
            (POINTER | BUTTON | KEY | SCROLL | LEAVE, _) => peer.drive(kind, data),
            (VIEW, None) => drop(peer.links.send(VIEW, data)),
            (VIEW, Some(phone)) => {
                let (Ok(request), Some((_, window))) = (serde_json::from_slice::<ViewRequest>(&data), peer.window.clone()) else { return };
                if request.extend {
                    let error = "Um celular não tem monitor extra visto daqui: escolha-o no próprio celular.".into();
                    return window.send(VIEW_INFO, &encode(&ViewInfo { error, ..ViewInfo::default() }));
                }
                let serial = phone.serial.clone();
                peer.recording = None;
                peer.recording = Some(Task::spawn(screen::show_phone(serial, request, window)));
            }
            // A janela ganhou e perdeu o foco.
            (CLIPBOARD, None) if peer.node.clipboard => self.copy_to(node),
            (CLIPBOARD_REQUEST, _) => self.request_clipboard(node),
            _ => {}
        }
    }
}
