//! Linux: portais do sistema (GNOME, KDE e outros com InputCapture e RemoteDesktop). Não
//! pedem root nem acesso aos dispositivos; é o próprio sistema que pergunta à pessoa.
mod arrange;
mod capture;
mod entrance;
mod extension;
mod host;
mod mirror;
mod place;
mod screens;
mod session;

pub use arrange::apply as apply_layout;
pub use capture::capture;
pub use extension::Extension;
pub use host::Host;
pub use screens::{monitors, screen_size};
