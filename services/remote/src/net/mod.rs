//! Por onde se chega a outro nó: todas as redes em comum, Bluetooth e o cabo USB do celular.
#[cfg(target_os = "linux")]
pub mod bluetooth;
pub mod dialer;
pub mod interfaces;
pub mod listener;

use crate::link::Medium;
use crate::wire::conn::{Reader, Writer};

pub const PORT: u16 = 8533;

/// Ligação já autenticada, pronta a ser um canal.
pub struct Connected {
    pub node: [u8; 16],
    pub reader: Reader,
    pub writer: Writer,
    pub medium: Medium,
    pub path: String,
    pub remote: String,
    pub dialed: bool,
}

/// O mesmo texto dos dois lados, seja quem for que ligou.
pub fn path(a: &str, b: &str) -> String {
    if a < b { format!("{a}|{b}") } else { format!("{b}|{a}") }
}
