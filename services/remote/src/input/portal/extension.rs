//! Monitor extra: o sistema cria um monitor virtual, que existe enquanto a sessão estiver
//! aberta e tem o tamanho que quem lê a imagem pedir.
use std::path::Path;

use anyhow::{Context, Result};
use ashpd::desktop::screencast::{CursorMode, Screencast, SelectSourcesOptions, SourceType};
use ashpd::desktop::{PersistMode, Session};

use crate::input::Source;

pub struct Extension {
    portal: Screencast,
    session: Option<Session<Screencast>>,
    node: u32,
}

impl Extension {
    pub async fn open(dir: &Path) -> Result<Extension> {
        let portal = Screencast::new().await?;
        let session = portal.create_session(Default::default()).await?;
        // Guardado desde já: se o resto falhar, a sessão fecha-se ao ser largada.
        let mut extension = Extension { portal, session: Some(session), node: 0 };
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

    /// A imagem do monitor; o tamanho pedido aqui é o que o monitor passa a ter.
    pub async fn source(&self, width: u32, height: u32) -> Result<Source> {
        let session = self.session.as_ref().context("o monitor extra foi fechado")?;
        let keep = self.portal.open_pipe_wire_remote(session, Default::default()).await?;
        let element = format!("pipewiresrc fd=3 path={} do-timestamp=true keepalive-time=500 ! video/x-raw,width={width},height={height}", self.node);
        Ok(Source { element, width: width.into(), height: height.into(), keep: Some(keep) })
    }
}

impl Drop for Extension {
    fn drop(&mut self) {
        if let Some(session) = self.session.take() {
            tokio::spawn(async move { session.close().await });
        }
    }
}
