//! Linux: portais do sistema (GNOME, KDE e outros com InputCapture e RemoteDesktop). Não
//! pedem root nem acesso aos dispositivos; é o próprio sistema que pergunta à pessoa.
mod capture;
mod extension;
mod host;
mod screens;
mod session;

pub use capture::capture;
pub use extension::Extension;
pub use host::Host;
pub use screens::screen_size;
