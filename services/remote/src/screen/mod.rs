//! Ver e ouvir o outro nó: quem mostra codifica, quem vê abre uma janela do navegador.
mod gdp;
mod nal;
mod pipeline;
mod recorder;
mod stream;
pub mod viewer;

#[cfg(target_os = "linux")]
pub use pipeline::launch;
pub use stream::{show_phone, stream};

use pipeline::share;
use recorder::record;

use tokio::sync::mpsc::UnboundedSender;

/// O que sai de quem mostra.
pub enum Media {
    Info { width: u32, height: u32 },
    Video { key: bool, micros: u64, data: Vec<u8> },
    Audio { micros: u64, data: Vec<u8> },
    Problem(String),
}

pub type Output = UnboundedSender<Media>;
