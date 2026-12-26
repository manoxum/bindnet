//! Serviço Bluetooth no BlueZ: é ele que atende o canal e entrega cada ligação.
use std::collections::HashMap;
use std::os::fd::OwnedFd;
use std::time::Duration;

use ashpd::zbus::zvariant::{self, ObjectPath, Value};
use ashpd::zbus::{self, Connection, Proxy, interface};
use tokio::sync::mpsc::Sender;

/// O mesmo que o app Android procura (ver BluetoothWire.kt).
pub const SERVICE: &str = "b17d0e7a-6c1f-4a6e-9a57-2b9f5a1c8533";
const PATH: &str = "/bindnet/bluetooth";
const AGAIN: Duration = Duration::from_secs(20);

struct Profile {
    accepted: Sender<(OwnedFd, String)>,
}

#[interface(name = "org.bluez.Profile1")]
impl Profile {
    async fn new_connection(&self, device: ObjectPath<'_>, fd: zvariant::OwnedFd, _properties: HashMap<String, zvariant::OwnedValue>) {
        let _ = self.accepted.send((fd.into(), address(device.as_str()))).await;
    }

    async fn request_disconnection(&self, _device: ObjectPath<'_>) {}

    async fn release(&self) {}
}

/// «/org/bluez/hci0/dev_AA_BB_…» → «AA:BB:…».
fn address(device: &str) -> String {
    device.rsplit("/dev_").next().unwrap_or_default().replace('_', ":")
}

async fn register(bus: &Connection, channel: u8, service: &str) -> zbus::Result<()> {
    let manager = Proxy::new(bus, "org.bluez", "/org/bluez", "org.bluez.ProfileManager1").await?;
    let options: HashMap<&str, Value> = HashMap::from([
        ("Name", Value::from("Bindnet")),
        ("Role", Value::from("server")),
        ("Channel", Value::from(u16::from(channel))),
        // Quem se liga prova o acordo no aperto de mão; não se pede emparelhamento.
        ("RequireAuthentication", Value::from(false)),
        ("RequireAuthorization", Value::from(false)),
    ]);
    manager.call("RegisterProfile", &(ObjectPath::try_from(PATH)?, service, options)).await
}

/// Publica e devolve o barramento, que tem de ficar aberto. Volta a registar de tempos a
/// tempos: um BlueZ reiniciado esquece o que lhe disseram.
pub async fn publish(accepted: Sender<(OwnedFd, String)>, channel: u8, service: &'static str) -> zbus::Result<Connection> {
    let bus = Connection::system().await?;
    bus.object_server().at(PATH, Profile { accepted }).await?;
    register(&bus, channel, service).await?;
    let again = bus.clone();
    tokio::spawn(async move {
        loop {
            tokio::time::sleep(AGAIN).await;
            let _ = register(&again, channel, service).await; // «já existe» é o normal
        }
    });
    Ok(bus)
}

#[cfg(test)]
mod tests {
    #[test]
    fn address_from_bluez_path() {
        assert_eq!(super::address("/org/bluez/hci0/dev_A0_D3_65_E6_49_4C"), "A0:D3:65:E6:49:4C");
    }
}
