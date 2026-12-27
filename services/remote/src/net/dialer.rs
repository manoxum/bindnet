use std::net::{IpAddr, SocketAddr};
use std::sync::{Arc, Mutex};
use std::time::Duration;

use anyhow::Result;
use socket2::{Domain, Protocol, Socket, Type};
use tokio::net::{TcpSocket, TcpStream};
use tokio::time::{sleep, timeout};

use super::{Connected, PORT, interfaces, listener::tune, path};
use crate::link::Set;
use crate::wire::conn::{self, NETWORK, Secret};

const FIRST_PAUSE: Duration = Duration::from_secs(1);
const MAX_PAUSE: Duration = Duration::from_secs(10);
const PATIENCE: Duration = Duration::from_secs(3);

/// Onde procurar um nó: os endereços do emparelhamento e os que ele próprio anuncia.
#[derive(Default)]
pub struct Places {
    pub hosts: Vec<String>,
    pub bluetooth: String,
}

/// Mantém um canal por cada caminho possível até ao nó. Acaba quando a tarefa é largada.
pub async fn keep(secret: Secret, places: Arc<Mutex<Places>>, links: Arc<Set>, connected: impl Fn(Connected) + Clone + Send + 'static) {
    let mut pause = FIRST_PAUSE;
    // À parte: ligar por Bluetooth demora segundos e não pode atrasar a volta à rede.
    let mut radio = tokio::task::JoinSet::new();
    loop {
        let before = links.links().len();
        let (hosts, bluetooth) = {
            let places = places.lock().unwrap();
            (places.hosts.clone(), places.bluetooth.clone())
        };
        let mut attempts = tokio::task::JoinSet::new();
        for (address, through) in routes(&hosts) {
            let known = through.as_ref().map(|(_, local)| path(&local.to_string(), &address.ip().to_string()));
            let used = links.links().iter().any(|link| known.as_ref().map_or(link.remote == address.ip().to_string(), |known| link.path == *known));
            if !used {
                let (secret, connected) = (secret.clone(), connected.clone());
                attempts.spawn(async move {
                    if let Ok(link) = dial(address, through, &secret).await {
                        connected(link);
                    }
                });
            }
        }
        while radio.try_join_next().is_some() {}
        if radio.is_empty() && !bluetooth.is_empty() && !links.links().iter().any(|link| link.medium.kind == "bluetooth") {
            let (secret, connected) = (secret.clone(), connected.clone());
            radio.spawn(async move {
                if let Ok(link) = dial_bluetooth(bluetooth, &secret).await {
                    connected(link);
                }
            });
        }
        attempts.join_all().await;
        pause = if links.links().is_empty() || links.links().len() > before { FIRST_PAUSE } else { (pause * 2).min(MAX_PAUSE) };
        sleep(pause).await;
    }
}

/// Placa por onde sair e o endereço dela.
type Through = Option<(String, IpAddr)>;

fn routes(hosts: &[String]) -> Vec<(SocketAddr, Through)> {
    let mut found = vec![];
    for ip in hosts.iter().filter_map(|host| host.parse::<IpAddr>().ok()).filter(|ip| !interfaces::is_own(ip)) {
        let near = interfaces::towards(&ip);
        if near.is_empty() && !matches!(ip, IpAddr::V6(v6) if v6.is_unicast_link_local()) {
            found.push((SocketAddr::new(ip, PORT), None));
        }
        for interface in near {
            let mut address = SocketAddr::new(ip, PORT);
            if let SocketAddr::V6(v6) = &mut address {
                v6.set_scope_id(interface.index.unwrap_or(0));
            }
            found.push((address, Some((interface.name.clone(), interface.ip()))));
        }
    }
    found
}

async fn dial(address: SocketAddr, through: Through, secret: &Secret) -> Result<Connected> {
    let socket = Socket::new(Domain::for_address(address), Type::STREAM, Some(Protocol::TCP))?;
    if let Some((_name, local)) = &through {
        // Duas placas na mesma rede: sem isto o sistema usava sempre a mesma.
        #[cfg(target_os = "linux")]
        let _ = socket.bind_device(Some(_name.as_bytes()));
        if local.is_ipv4() {
            socket.bind(&SocketAddr::new(*local, 0).into())?;
        }
    }
    socket.set_nonblocking(true)?;
    let stream: TcpStream = timeout(PATIENCE, TcpSocket::from_std_stream(socket.into()).connect(address)).await??;
    tune(&stream);
    let local = stream.local_addr()?.ip();
    let remote = address.ip().to_string();
    let (reader, writer) = conn::dial(Box::new(stream), NETWORK, secret).await?;
    Ok(Connected { node: secret.id, reader, writer, medium: interfaces::medium_for(&local), path: path(&local.to_string(), &remote), remote, dialed: true })
}

#[cfg(target_os = "linux")]
async fn dial_bluetooth(address: String, secret: &Secret) -> Result<Connected> {
    let stream = super::bluetooth::dial(&address).await?;
    let (reader, writer) = conn::dial(Box::new(stream), conn::BLUETOOTH, secret).await?;
    Ok(Connected { node: secret.id, reader, writer, medium: super::bluetooth::medium(), path: "bluetooth".into(), remote: address, dialed: true })
}

#[cfg(not(target_os = "linux"))]
async fn dial_bluetooth(_: String, _: &Secret) -> Result<Connected> {
    anyhow::bail!("Bluetooth indisponível neste sistema")
}
