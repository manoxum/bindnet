//! RFCOMM no canal fixo 22. Quem se liga tem ainda de passar o aperto de mão do acordo.
//! Publicado no BlueZ como serviço, para o Android o encontrar sem emparelhar.
use std::io::{Error, Result};
use std::os::fd::{AsRawFd, FromRawFd, OwnedFd};
use std::time::Duration;

use tokio::net::UnixStream;

use super::{Connected, listener::Secrets};
use crate::link::Medium;
use crate::wire::conn;

#[path = "profile.rs"]
mod profile;

const CHANNEL: u8 = 22;
const RFCOMM: i32 = 3;
const RETRY: Duration = Duration::from_secs(20);

#[repr(C)]
struct Address {
    family: libc::sa_family_t,
    device: [u8; 6],
    channel: u8,
}

fn check(result: i32) -> Result<i32> {
    if result < 0 { Err(Error::last_os_error()) } else { Ok(result) }
}

fn socket() -> Result<OwnedFd> {
    let fd = check(unsafe { libc::socket(libc::AF_BLUETOOTH, libc::SOCK_STREAM | libc::SOCK_CLOEXEC, RFCOMM) })?;
    Ok(unsafe { OwnedFd::from_raw_fd(fd) })
}

fn address(device: [u8; 6]) -> (Address, libc::socklen_t) {
    (Address { family: libc::AF_BLUETOOTH as _, device, channel: CHANNEL }, size_of::<Address>() as _)
}

/// «A0:D3:…» na ordem em que o núcleo a guarda.
fn parse(text: &str) -> Option<[u8; 6]> {
    let mut bytes = text.split(':').map(|part| u8::from_str_radix(part, 16).ok()).collect::<Option<Vec<_>>>()?;
    bytes.reverse();
    bytes.try_into().ok()
}

/// Leitura e escrita num socket são iguais seja qual for a família: o tokio só vê um fluxo.
fn stream(fd: OwnedFd) -> Result<UnixStream> {
    let stream = std::os::unix::net::UnixStream::from(fd);
    stream.set_nonblocking(true)?;
    UnixStream::from_std(stream)
}

pub async fn dial(device: &str) -> Result<UnixStream> {
    let device = parse(device).ok_or_else(|| Error::other("endereço Bluetooth inválido"))?;
    let connected = tokio::task::spawn_blocking(move || {
        let fd = socket()?;
        let patience = libc::timeval { tv_sec: 8, tv_usec: 0 };
        unsafe { libc::setsockopt(fd.as_raw_fd(), libc::SOL_SOCKET, libc::SO_SNDTIMEO, (&raw const patience).cast(), size_of_val(&patience) as _) };
        let (target, size) = address(device);
        check(unsafe { libc::connect(fd.as_raw_fd(), (&raw const target).cast(), size) })?;
        Ok::<_, Error>(fd)
    });
    stream(connected.await.map_err(Error::other)??)
}

pub fn medium() -> Medium {
    Medium { kind: "bluetooth", name: "Bluetooth".into() }
}

/// Atende enquanto houver Bluetooth; volta a tentar se for ligado depois.
pub async fn serve(secrets: Secrets, connected: impl Fn(Connected) + Clone + Send + 'static) {
    let (accepted, mut incoming) = tokio::sync::mpsc::channel(4);
    let published = profile::publish(accepted.clone(), CHANNEL, profile::SERVICE).await;
    // Sem o BlueZ a publicar, atende-se o canal à mão: serve entre computadores.
    let _bus = match published {
        Ok(bus) => Some(bus),
        Err(problem) => {
            eprintln!("Bluetooth sem serviço publicado (o celular não o encontra): {problem}");
            std::thread::spawn(move || {
                while !accepted.is_closed() {
                    let _ = listen(&accepted);
                    std::thread::sleep(RETRY);
                }
            });
            None
        }
    };
    while let Some((fd, remote)) = incoming.recv().await {
        let (secrets, connected) = (secrets.clone(), connected.clone());
        tokio::spawn(async move {
            eprintln!("Bluetooth: ligação recebida de {remote}");
            let Ok(stream) = stream(fd) else { return };
            let find = |id: &[u8; 16]| secrets.lock().unwrap().iter().find(|secret| secret.id == *id).cloned();
            match conn::accept(Box::new(stream), find).await {
                Ok((reader, writer, node, _)) => {
                    eprintln!("Bluetooth: canal aberto com {remote}");
                    connected(Connected { node, reader, writer, medium: medium(), path: "bluetooth".into(), remote, dialed: false });
                }
                Err(problem) => eprintln!("Bluetooth: aperto de mão recusado a {remote}: {problem:#}"),
            }
        });
    }
}

fn listen(accepted: &tokio::sync::mpsc::Sender<(OwnedFd, String)>) -> Result<()> {
    let fd = socket()?;
    let (own, size) = address([0; 6]);
    check(unsafe { libc::bind(fd.as_raw_fd(), (&raw const own).cast(), size) })?;
    check(unsafe { libc::listen(fd.as_raw_fd(), 2) })?;
    loop {
        let (mut from, mut size) = address([0; 6]);
        let client = check(unsafe { libc::accept4(fd.as_raw_fd(), (&raw mut from).cast(), &mut size, libc::SOCK_CLOEXEC) })?;
        let client = unsafe { OwnedFd::from_raw_fd(client) };
        let device: Vec<String> = from.device.iter().rev().map(|byte| format!("{byte:02X}")).collect();
        if accepted.blocking_send((client, device.join(":"))).is_err() {
            return Ok(());
        }
    }
}

/// Endereço do adaptador; vazio sem Bluetooth. Vale mesmo desligado: lê-se só no arranque
/// e quem o ligar depois tem de poder usar o canal.
pub async fn own_address() -> String {
    async fn read() -> ashpd::zbus::Result<String> {
        let bus = ashpd::zbus::Connection::system().await?;
        let adapter = ashpd::zbus::Proxy::new(&bus, "org.bluez", "/org/bluez/hci0", "org.bluez.Adapter1").await?;
        adapter.get_property("Address").await
    }
    read().await.unwrap_or_default()
}

#[cfg(test)]
mod tests {
    /// Fala com o BlueZ deste computador, num canal e serviço só do ensaio:
    /// cargo test bluez -- --ignored
    #[tokio::test]
    #[ignore = "precisa de Bluetooth ligado"]
    async fn bluez_publishes_the_service() {
        let (accepted, _incoming) = tokio::sync::mpsc::channel(1);
        let _connection = super::profile::publish(accepted, 27, "b17d0e7a-6c1f-4a6e-9a57-2b9f5a1c85ff").await.unwrap();
    }

    #[test]
    fn address_is_little_endian() {
        assert_eq!(super::parse("A0:D3:65:E6:49:4C"), Some([0x4C, 0x49, 0xE6, 0x65, 0xD3, 0xA0]));
        assert_eq!(super::parse("A0:D3:65"), None);
    }
}
