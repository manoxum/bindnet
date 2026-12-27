//! Monitor extra: o sistema cria um monitor virtual, que existe enquanto a sessão estiver
//! aberta e tem o tamanho que quem lê a imagem pedir.
use std::path::Path;
use std::time::Duration;

use anyhow::{Context, Result};
use ashpd::desktop::screencast::{CursorMode, Screencast, SelectSourcesOptions, SourceType};
use ashpd::desktop::{PersistMode, Session};
use tokio::process::Child;
use tokio::sync::Mutex;
use tokio::time::sleep;

use super::mirror::{self, Mirror, convert};
use super::place;
use crate::input::Source;
use crate::screen;
use crate::wire::frames::Side;

pub struct Extension {
    portal: Screencast,
    session: Option<Session<Screencast>>,
    node: u32,
    feed: Mutex<Option<Feed>>,
    /// Lado deste ecrã onde o monitor deve ficar; sem ele decide o sistema.
    side: Option<Side>,
}

/// A captura de onde sai a imagem, para um tamanho. Largar fecha tudo.
struct Feed {
    size: (u32, u32),
    mirror: Mirror,
    /// Lê o monitor virtual e deita fora: é o que o mantém aberto.
    _keeper: Child,
}

impl Extension {
    pub async fn open(dir: &Path) -> Result<Extension> {
        let portal = Screencast::new().await?;
        let session = portal.create_session(Default::default()).await?;
        // Guardado desde já: se o resto falhar, a sessão fecha-se ao ser largada.
        let mut extension = Extension { portal, session: Some(session), node: 0, feed: Mutex::new(None), side: None };
        let saved = dir.join("remote-extension.token");
        let token = std::fs::read_to_string(&saved).ok();
        let session = extension.session.as_ref().context("sem sessão")?;
        let sources = SelectSourcesOptions::default()
            .set_sources(ashpd::enumflags2::BitFlags::from(SourceType::Virtual))
            .set_cursor_mode(CursorMode::Embedded)
            .set_persist_mode(PersistMode::ExplicitlyRevoked)
            .set_restore_token(token.as_deref())
            .set_multiple(false);
        extension.portal.select_sources(session, sources).await?.response().context("o sistema não aceita monitores virtuais")?;
        let granted = extension.portal.start(session, None, Default::default()).await?.response().context("o monitor extra não foi autorizado")?;
        if let Some(token) = granted.restore_token() {
            crate::files::write_private(&saved, token.as_bytes())?;
        }
        extension.node = granted.streams().first().context("o sistema não criou o monitor extra")?.pipe_wire_node_id();
        Ok(extension)
    }

    pub fn beside(mut self, side: Option<Side>) -> Extension {
        self.side = side;
        self
    }

    /// A imagem do monitor; o tamanho pedido aqui é o que o monitor passa a ter.
    pub async fn source(&self, width: u32, height: u32) -> Result<Source> {
        let mut feed = self.feed.lock().await;
        if feed.as_ref().is_none_or(|feed| feed.size != (width, height)) {
            *feed = None;
            match self.open_feed(width, height).await {
                Ok(opened) => *feed = Some(opened),
                // Sem a API do GNOME envia-se o próprio monitor virtual.
                Err(problem) => eprintln!("o ponteiro pode não se ver no monitor extra: {problem:#}"),
            }
        }
        let (path, keep) = match feed.as_ref() {
            Some(feed) => (format!("path={}", feed.mirror.node), None),
            None => (format!("fd=3 path={}", self.node), Some(self.remote().await?)),
        };
        let size = format!("width={width},height={height}");
        let element = format!("pipewiresrc {path} do-timestamp=true keepalive-time=500 ! {}", convert(&size, keep.is_none()).await);
        Ok(Source { element, width: width.into(), height: height.into(), keep })
    }

    async fn remote(&self) -> Result<std::os::fd::OwnedFd> {
        let session = self.session.as_ref().context("o monitor extra foi fechado")?;
        Ok(self.portal.open_pipe_wire_remote(session, Default::default()).await?)
    }

    /// O monitor virtual só existe quando alguém o lê, e a sua própria captura não entrega
    /// imagem quando só o ponteiro se mexe: por isso capta-se também como um monitor normal.
    async fn open_feed(&self, width: u32, height: u32) -> Result<Feed> {
        let before = mirror::virtual_monitors().await?;
        let line = format!("pipewiresrc fd=3 path={} ! video/x-raw,width={width},height={height} ! fakesink sync=false", self.node);
        let keeper = screen::launch(&line, Some(self.remote().await?))?;
        for attempt in 0..40 {
            sleep(Duration::from_millis(100)).await;
            let now = mirror::virtual_monitors().await?;
            // O novo; ao mudar de tamanho o monitor já existia e é o único.
            let found = now.iter().find(|name| !before.contains(name)).or_else(|| now.first().filter(|_| attempt > 10 && now.len() == 1));
            if let Some(name) = found {
                if let Some(side) = self.side
                    && let Err(problem) = place::beside(name, side).await
                {
                    eprintln!("o monitor extra ficou onde o sistema o pôs: {problem:#}");
                }
                let mirror = Mirror::open(name).await?;
                return Ok(Feed { size: (width, height), mirror, _keeper: keeper });
            }
        }
        anyhow::bail!("o monitor virtual não apareceu")
    }
}

impl Drop for Extension {
    fn drop(&mut self) {
        if let Some(session) = self.session.take() {
            tokio::spawn(async move { session.close().await });
        }
    }
}
