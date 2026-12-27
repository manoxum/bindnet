use std::time::Duration;

use tokio::time::Instant;

use super::{Hub, Peer};
use crate::ipc::{LinkStatus, NodeStatus, Status, Tell, tell};

/// O painel dá o agente por fechado sem notícias em 30 s.
const AT_LEAST: Duration = Duration::from_secs(10);

impl Hub {
    /// Conta o estado ao painel se mudou, ou de vez em quando.
    pub fn tell(&mut self, always: bool) {
        let target = self.pilot.target();
        let problems = [&self.problems.network, &self.problems.capture, &self.problems.host];
        let status = Status {
            host: self.name.clone(),
            os: std::env::consts::OS,
            width: self.size.0,
            height: self.size.1,
            problem: problems.into_iter().filter(|text| !text.is_empty()).cloned().collect::<Vec<_>>().join(" "),
            adb_devices: self.devices.clone(),
            screens: self.monitors.clone(),
            nodes: self.peers.iter().map(|(id, peer)| (id.clone(), status_of(peer, target.as_ref() == Some(id)))).collect(),
        };
        if always || status != self.told || self.told_at.elapsed() > AT_LEAST {
            tell(&Tell::Status(&status));
            (self.told, self.told_at) = (status, Instant::now());
        }
    }
}

fn status_of(peer: &Peer, driving: bool) -> NodeStatus {
    let (control, bulk) = (peer.links.control(), peer.links.bulk());
    let mut links: Vec<LinkStatus> = peer
        .links
        .links()
        .iter()
        .map(|link| {
            let used_by = |other: &std::sync::Arc<crate::link::Link>| std::sync::Arc::ptr_eq(link, other);
            // Décimas chegam: evita um aviso por cada microssegundo.
            let latency_ms = link.measured().map(|rtt| (rtt.as_secs_f64() * 10000.0).round() / 10.0);
            let usage = if control.as_ref().is_some_and(used_by) {
                "control"
            } else if !peer.sending.is_empty() && bulk.as_ref().is_some_and(|route| used_by(&route.link)) {
                "files"
            } else {
                "idle"
            };
            LinkStatus { name: link.medium.name.clone(), kind: link.medium.kind, latency_ms, usage }
        })
        .collect();
    let size = peer.reachable();
    if peer.phone.is_some() && size.is_some() {
        links.push(LinkStatus { name: "USB (adb)".into(), kind: "usb", latency_ms: Some(0.0), usage: "control" });
    }
    let (width, height) = size.unwrap_or_default();
    let refused = peer.connected() && !peer.node.mobile && peer.node.is_mine_to_control() && peer.greeting.as_ref().is_some_and(|greeting| !greeting.accepts);
    NodeStatus {
        connected: peer.connected() || size.is_some(),
        controlling: driving || peer.window.is_some(),
        controlled: peer.is_controlling_me(),
        width: width as u32,
        height: height as u32,
        problem: if refused { "O outro computador ainda não deu a permissão do sistema para ser controlado.".into() } else { String::new() },
        links,
        screens: peer.greeting.as_ref().map(|greeting| greeting.screens.clone()).unwrap_or_default(),
    }
}
