//! Janela com o ecrã do outro nó: uma página local que o navegador descodifica com a placa
//! gráfica. Só abre com o segredo do endereço, que serve para uma janela.
use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex};

use anyhow::{Context, Result, ensure};
use futures_util::{SinkExt, StreamExt};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream};
use tokio::sync::Notify;
use tokio::sync::mpsc::{Sender, UnboundedSender, channel, error::TrySendError};
use tokio_tungstenite::tungstenite::{Bytes, Message, handshake::derive_accept_key, protocol::Role};

use crate::phone::adb::command;

const PAGE: &str = include_str!("viewer.html");
/// Molduras à espera da janela, uns dez segundos: com mais, ela deixou de responder.
const WAITING: usize = 1500;

pub enum Event {
    Opened { node: String, window: u64, screen: Screen },
    Frame { node: String, kind: u8, data: Vec<u8> },
    Closed { node: String, window: u64 },
}

/// Por onde se envia a uma janela aberta.
#[derive(Clone)]
pub struct Screen {
    frames: Sender<Message>,
    stuck: Arc<Notify>,
}

impl Screen {
    pub fn send(&self, kind: u8, data: &[u8]) {
        let message = Message::Binary([&[kind][..], data].concat().into());
        if let Err(TrySendError::Full(_)) = self.frames.try_send(message) {
            self.stuck.notify_one();
        }
    }
}

pub struct Viewer {
    port: u16,
    /// Segredo do endereço → nó.
    tickets: Arc<Mutex<HashMap<String, String>>>,
}

impl Viewer {
    pub async fn start(events: UnboundedSender<Event>) -> Result<Viewer> {
        let listener = TcpListener::bind(("127.0.0.1", 0)).await?;
        let viewer = Viewer { port: listener.local_addr()?.port(), tickets: Arc::default() };
        let (tickets, port) = (viewer.tickets.clone(), viewer.port);
        tokio::spawn(async move {
            while let Ok((stream, _)) = listener.accept().await {
                let (tickets, events) = (tickets.clone(), events.clone());
                tokio::spawn(async move {
                    let _ = answer(stream, port, tickets, events).await;
                });
            }
        });
        Ok(viewer)
    }

    pub fn open(&self, node: &str, name: &str, monitor: bool) -> Result<()> {
        let mut secret = [0; 24];
        getrandom::fill(&mut secret).map_err(|problem| anyhow::anyhow!("{problem}"))?;
        let secret: String = secret.iter().map(|byte| format!("{byte:02x}")).collect();
        let title: String = name.bytes().map(|byte| format!("%{byte:02X}")).collect();
        self.tickets.lock().unwrap().insert(secret.clone(), node.into());
        let mode = if monitor { "monitor" } else { "" };
        open_window(&format!("http://127.0.0.1:{}/#{secret}/{title}/{mode}", self.port))
    }
}

/// Um navegador em modo de aplicação parece um programa; sem ele, um separador normal.
fn open_window(address: &str) -> Result<()> {
    let app = format!("--app={address}");
    #[cfg(windows)]
    let known = [r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe", r"C:\Program Files\Google\Chrome\Application\chrome.exe"];
    #[cfg(not(windows))]
    let known = ["google-chrome", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"];
    for browser in known {
        if let Ok(mut child) = command(browser).arg(&app).kill_on_drop(false).spawn() {
            tokio::spawn(async move { child.wait().await });
            return Ok(());
        }
    }
    let opener = if cfg!(windows) { "explorer" } else { "xdg-open" };
    let mut child = command(opener).arg(address).kill_on_drop(false).spawn().context("não há navegador para mostrar o ecrã")?;
    tokio::spawn(async move { child.wait().await });
    Ok(())
}

fn header<'a>(head: &'a str, name: &str) -> Option<&'a str> {
    head.lines().filter_map(|line| line.split_once(':')).find(|(key, _)| key.eq_ignore_ascii_case(name)).map(|(_, value)| value.trim())
}

async fn answer(mut stream: TcpStream, port: u16, tickets: Arc<Mutex<HashMap<String, String>>>, events: UnboundedSender<Event>) -> Result<()> {
    stream.set_nodelay(true)?;
    let mut head = vec![];
    while !head.ends_with(b"\r\n\r\n") {
        ensure!(head.len() < 16 << 10, "pedido grande demais");
        head.push(stream.read_u8().await?);
    }
    let head = String::from_utf8(head)?;
    let own = format!("127.0.0.1:{port}");
    // Outra página, mesmo com um nome que aponte para aqui, não entra.
    ensure!(header(&head, "host") == Some(&own), "origem estranha");
    let path = head.split(' ').nth(1).unwrap_or_default();
    let Some(key) = header(&head, "sec-websocket-key") else {
        let (status, body) = if path == "/" { ("200 OK", PAGE) } else { ("404 Not Found", "") };
        let policy = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self' ws:";
        let reply = format!(
            "HTTP/1.1 {status}\r\nContent-Type: text/html; charset=utf-8\r\nContent-Security-Policy: {policy}\r\nCache-Control: no-store\r\nConnection: close\r\nContent-Length: {}\r\n\r\n{body}",
            body.len()
        );
        return Ok(stream.write_all(reply.as_bytes()).await?);
    };
    ensure!(header(&head, "origin") == Some(&format!("http://{own}")), "origem estranha");
    let node = tickets.lock().unwrap().remove(path.trim_start_matches('/')).context("esta janela já não é válida")?;
    let accept = derive_accept_key(key.as_bytes());
    let reply = format!("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: {accept}\r\n\r\n");
    stream.write_all(reply.as_bytes()).await?;
    window(stream, node, events).await
}

async fn window(stream: TcpStream, node: String, events: UnboundedSender<Event>) -> Result<()> {
    static NEXT: AtomicU64 = AtomicU64::new(1);
    let window = NEXT.fetch_add(1, Ordering::Relaxed);
    let socket = tokio_tungstenite::WebSocketStream::from_raw_socket(stream, Role::Server, None).await;
    let (mut write, mut read) = socket.split();
    let (frames, mut waiting) = channel(WAITING);
    let stuck = Arc::new(Notify::new());
    let screen = Screen { frames, stuck: stuck.clone() };
    events.send(Event::Opened { node: node.clone(), window, screen })?;
    let send = async {
        while let Some(message) = waiting.recv().await {
            if write.send(message).await.is_err() {
                return;
            }
        }
    };
    let receive = async {
        while let Some(Ok(message)) = read.next().await {
            if let Message::Binary(data) = message
                && let Some((&kind, data)) = Bytes::as_ref(&data).split_first()
            {
                let _ = events.send(Event::Frame { node: node.clone(), kind, data: data.to_vec() });
            }
        }
    };
    tokio::select! { _ = send => {}, _ = receive => {}, _ = stuck.notified() => {} }
    events.send(Event::Closed { node, window })?;
    Ok(())
}
