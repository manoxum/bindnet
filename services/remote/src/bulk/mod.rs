//! Ficheiros em blocos confirmados: mudam de canal a meio e nunca tapam o controle.
mod pace;
mod receiver;
mod sender;
#[cfg(test)]
mod tests;

pub use receiver::{Receiver, Target};
pub use sender::{Lost, Sender};
