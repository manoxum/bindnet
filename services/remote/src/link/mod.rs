//! Canais até outro nó: prioridades de envio, medição e escolha.
mod channel;
mod queue;
#[cfg(test)]
pub mod road;
mod set;

pub use channel::{Link, Medium};
pub use set::Set;
