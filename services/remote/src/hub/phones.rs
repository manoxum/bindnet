use super::{Event, Hub};
use crate::phone::Phone;

impl Hub {
    /// Liga cada celular emparelhado ao seu aparelho adb. Com um só de cada, não é preciso
    /// escolher no painel.
    pub fn attach_phones(&mut self) {
        let wanted = |peer: &super::Peer| peer.node.mobile && (peer.node.is_mine_to_control() || peer.node.shows_mine());
        let alone = self.peers.values().filter(|peer| wanted(peer)).count() == 1;
        for peer in self.peers.values_mut() {
            let chosen = match (wanted(peer), &peer.node.adb_serial) {
                (false, _) => None,
                (true, serial) if serial.is_empty() => self.devices.first().filter(|_| alone && self.devices.len() == 1),
                (true, serial) => self.devices.iter().find(|device| device.serial == *serial),
            };
            if peer.phone.as_ref().map(|phone| &phone.serial) == chosen.map(|device| &device.serial) {
                continue;
            }
            peer.phone_screen = None;
            peer.phone_held.release();
            self.pilot.forget(&peer.node.id);
            peer.phone = chosen.map(|device| {
                let (node, events) = (peer.node.id.clone(), self.events.clone());
                Phone::attach(device.serial.clone(), move |screen| drop(events.send(Event::Phone { node: node.clone(), screen })))
            });
        }
    }
}
