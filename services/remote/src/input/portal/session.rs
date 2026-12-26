//! Sessão RemoteDesktop: injetar e, se o acordo o permitir, partilhar o ecrã. O sistema
//! pergunta uma vez; o testemunho guardado evita perguntar de novo.
use std::os::fd::OwnedFd;
use std::path::{Path, PathBuf};

use anyhow::{Result, ensure};
use ashpd::desktop::remote_desktop::{DeviceType, RemoteDesktop, SelectDevicesOptions};
use ashpd::desktop::screencast::{CursorMode, Screencast, SelectSourcesOptions, SourceType};
use ashpd::desktop::{PersistMode, Session};

/// Ecrã partilhado: nó do PipeWire e tamanho em píxeis lógicos.
#[derive(Clone, Copy, Debug)]
pub struct Shared {
    pub node: u32,
    pub width: f64,
    pub height: f64,
}

pub struct Desktop {
    pub portal: RemoteDesktop,
    pub session: Session<RemoteDesktop>,
    pub shared: Option<Shared>,
}

pub fn saved_token(dir: &Path, screen: bool) -> PathBuf {
    dir.join(if screen { "remote-screen.token" } else { "remote-input.token" })
}

impl Desktop {
    pub async fn open(dir: &Path, screen: bool) -> Result<Desktop> {
        let saved = saved_token(dir, screen);
        let token = std::fs::read_to_string(&saved).ok();
        let portal = RemoteDesktop::new().await?;
        let session = portal.create_session(Default::default()).await?;
        let devices = SelectDevicesOptions::default()
            .set_devices(DeviceType::Keyboard | DeviceType::Pointer)
            .set_persist_mode(PersistMode::ExplicitlyRevoked)
            .set_restore_token(token.as_deref());
        portal.select_devices(&session, devices).await?.response()?;
        if screen {
            let sources = SelectSourcesOptions::default()
                .set_sources(ashpd::enumflags2::BitFlags::from(SourceType::Monitor))
                .set_cursor_mode(CursorMode::Embedded)
                .set_multiple(false);
            Screencast::new().await?.select_sources(&session, sources).await?.response()?;
        }
        let granted = portal.start(&session, None, Default::default()).await?.response()?;
        // O diálogo deixa partilhar sem dar o rato e o teclado; isso não se guarda.
        ensure!(
            granted.devices().contains(DeviceType::Keyboard | DeviceType::Pointer),
            "falta ativar «Permitir interação remota» no pedido do sistema. Desligue e volte a ligar o controle para ele aparecer outra vez."
        );
        if let Some(token) = granted.restore_token() {
            crate::files::write_private(&saved, token.as_bytes())?;
        }
        let shared = granted.streams().first().map(|stream| {
            let (width, height) = stream.size().unwrap_or((1920, 1080));
            Shared { node: stream.pipe_wire_node_id(), width: width.into(), height: height.into() }
        });
        Ok(Desktop { portal, session, shared })
    }

    /// Ligação ao PipeWire que só vê o ecrã partilhado.
    pub async fn pipewire(&self) -> Result<OwnedFd> {
        Ok(Screencast::new().await?.open_pipe_wire_remote(&self.session, Default::default()).await?)
    }
}
