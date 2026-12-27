//! Sistemas onde ainda não se captura nem injeta. Ver o ecrã de outros nós funciona.
use std::path::PathBuf;

use anyhow::{Result, bail};
use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender};

use super::{Act, Grab, Input, Source};

const MISSING: &str = "este sistema ainda não é suportado";

pub struct Host;

impl Host {
    pub fn new(_: PathBuf) -> Host {
        Host
    }
    pub fn allowed(&self, _: bool) -> bool {
        true
    }
    pub async fn open(&self, _: bool) -> Result<()> {
        bail!(MISSING)
    }
    pub async fn close(&self) {}
    pub async fn extension(&self) -> anyhow::Result<crate::input::Extension> {
        crate::input::Extension::open(std::path::Path::new("")).await
    }

    pub async fn screen(&self) -> Result<Source> {
        bail!(MISSING)
    }
    pub async fn act(&self, _: Act) -> Result<()> {
        bail!(MISSING)
    }
}

pub async fn capture(mut requests: UnboundedReceiver<Grab>, inputs: UnboundedSender<Input>) {
    while let Some(request) = requests.recv().await {
        if matches!(&request, Grab::Edges(edges) if !edges.is_empty()) {
            let _ = inputs.send(Input::Problem(format!("Não é possível captar o rato e o teclado: {MISSING}.")));
        }
    }
}

pub async fn screen_size() -> Option<(u32, u32)> {
    None
}

/// Cada monitor em separado só existe no Linux; aqui o conjunto conta como um.
pub async fn monitors() -> Vec<crate::wire::messages::Monitor> {
    vec![]
}

pub async fn apply_layout(_: crate::ipc::Cells) -> anyhow::Result<()> {
    Ok(())
}

/// Só o Linux cria monitores virtuais.
pub struct Extension;

impl Extension {
    pub async fn open(_: &std::path::Path) -> anyhow::Result<Extension> {
        anyhow::bail!("o monitor extra só existe quando o computador principal é Linux")
    }
    pub fn beside(self, _: Option<crate::wire::frames::Side>) -> Extension {
        self
    }
    pub async fn source(&self, _: u32, _: u32) -> anyhow::Result<crate::input::Source> {
        anyhow::bail!("sem monitor extra")
    }
}
