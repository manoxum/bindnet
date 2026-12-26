use std::net::{Ipv4Addr, Ipv6Addr, SocketAddr};
use std::sync::{Arc, Mutex};

use anyhow::{Context, Result};
use socket2::{Domain, Protocol, Socket, Type};
use tokio::net::{TcpListener, TcpStream};
use tokio::sync::Semaphore;

use super::{Connected, PORT, interfaces, path};
use crate::wire::conn::{self, Secret};

/// Acordos válidos agora: quem não estiver aqui não entra.
pub type Secrets = Arc<Mutex<Vec<Secret>>>;

/// Apertos de mão a decorrer ao mesmo tempo; o resto espera.
const HANDSHAKES: usize = 16;

pub fn bind() -> Result<TcpListener> {
    // Um só socket para IPv4 e IPv6; sem IPv6 no sistema fica só o primeiro.
    let open = |domain, address: SocketAddr| -> std::io::Result<TcpListener> {
        let socket = Socket::new(domain, Type::STREAM, Some(Protocol::TCP))?;
        if domain == Domain::IPV6 {
            socket.set_only_v6(false)?;
        }
        #[cfg(unix)]
        socket.set_reuse_address(true)?;
        socket.bind(&address.into())?;
        socket.listen(16)?;
        socket.set_nonblocking(true)?;
        TcpListener::from_std(socket.into())
    };
    open(Domain::IPV6, (Ipv6Addr::UNSPECIFIED, PORT).into())
        .or_else(|_| open(Domain::IPV4, (Ipv4Addr::UNSPECIFIED, PORT).into()))
        .with_context(|| format!("a porta {PORT} já está em uso"))
}

pub async fn serve(listener: TcpListener, secrets: Secrets, connected: impl Fn(Connected) + Clone + Send + 'static) {
    let room = Arc::new(Semaphore::new(HANDSHAKES));
    loop {
        let permit = room.clone().acquire_owned().await;
        let Ok((stream, _)) = listener.accept().await else { continue };
        let (secrets, connected) = (secrets.clone(), connected.clone());
        tokio::spawn(async move {
            if let Ok(link) = accept(stream, secrets).await {
                connected(link);
            }
            drop(permit);
        });
    }
}

async fn accept(stream: TcpStream, secrets: Secrets) -> Result<Connected> {
    tune(&stream);
    let (local, remote) = (stream.local_addr()?.ip().to_canonical(), stream.peer_addr()?.ip().to_canonical());
    let find = |id: &[u8; 16]| secrets.lock().unwrap().iter().find(|secret| secret.id == *id).cloned();
    let (reader, writer, node, _) = conn::accept(Box::new(stream), find).await?;
    let (local_text, remote) = (local.to_string(), remote.to_string());
    Ok(Connected { node, reader, writer, medium: interfaces::medium_for(&local), path: path(&local_text, &remote), remote, dialed: false })
}

/// Pouco no núcleo: o que ainda não saiu espera na nossa fila, onde as teclas passam à
/// frente. A marca põe os pacotes na fila de voz do Wi-Fi.
pub fn tune(stream: &TcpStream) {
    let _ = stream.set_nodelay(true);
    #[cfg(target_os = "linux")]
    {
        use std::os::fd::AsRawFd;
        let set = |level, name, value: libc::c_int| unsafe {
            libc::setsockopt(stream.as_raw_fd(), level, name, (&raw const value).cast(), size_of_val(&value) as _);
        };
        set(libc::IPPROTO_TCP, libc::TCP_NOTSENT_LOWAT, 16 << 10);
        set(libc::IPPROTO_IP, libc::IP_TOS, 0xB8);
    }
}
