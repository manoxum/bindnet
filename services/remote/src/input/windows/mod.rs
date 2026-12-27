//! Windows: ganchos de baixo nível para capturar e SendInput para injetar. Não pede
//! permissões, mas as janelas abertas como administrador não aceitam gestos deste programa.
mod capture;
mod host;

pub use capture::capture;
pub use host::Host;

use windows_sys::Win32::UI::WindowsAndMessaging::{GetSystemMetrics, SM_CXVIRTUALSCREEN, SM_CYVIRTUALSCREEN, SM_XVIRTUALSCREEN, SM_YVIRTUALSCREEN};

use super::edge::Area;

/// Todos os ecrãs, em píxeis.
fn desktop() -> Area {
    let [x, y, width, height] =
        [SM_XVIRTUALSCREEN, SM_YVIRTUALSCREEN, SM_CXVIRTUALSCREEN, SM_CYVIRTUALSCREEN].map(|what| f64::from(unsafe { GetSystemMetrics(what) }));
    Area { x, y, width, height }
}

pub async fn screen_size() -> Option<(u32, u32)> {
    let area = desktop();
    Some((area.width as u32, area.height as u32))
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
