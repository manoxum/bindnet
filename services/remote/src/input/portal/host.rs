use std::path::PathBuf;
use std::sync::Arc;
use std::time::Duration;

use anyhow::{Context, Result};
use ashpd::desktop::remote_desktop::{Axis, KeyState};
use tokio::sync::Mutex;

use super::Extension;
use super::capture::explain;
use super::entrance;
use super::session::{Desktop, saved_token};
use super::{monitors, screen_size};
use crate::clipboard::linux;
use crate::input::{Act, Source, keys};

/// Este computador visto por quem o controla: uma sessão do sistema, aberta só enquanto há
/// quem a possa usar.
pub struct Host {
    dir: PathBuf,
    now: Mutex<Option<(bool, Arc<Desktop>)>>,
}

fn state(down: bool) -> KeyState {
    if down { KeyState::Pressed } else { KeyState::Released }
}

const PASTED: Duration = Duration::from_millis(150);

impl Host {
    pub async fn extension(&self) -> Result<Extension> {
        Extension::open(&self.dir).await
    }

    pub fn new(dir: PathBuf) -> Host {
        Host { dir, now: Mutex::new(None) }
    }

    /// A pessoa já autorizou antes: abrir não volta a perguntar.
    pub fn allowed(&self, screen: bool) -> bool {
        saved_token(&self.dir, screen).exists()
    }

    pub async fn open(&self, screen: bool) -> Result<()> {
        let mut now = self.now.lock().await;
        if now.as_ref().is_some_and(|(with_screen, _)| *with_screen == screen) {
            return Ok(());
        }
        *now = None;
        let desktop = Desktop::open(&self.dir, screen).await.map_err(|problem| anyhow::anyhow!(explain(&problem)))?;
        *now = Some((screen, Arc::new(desktop)));
        Ok(())
    }

    pub async fn close(&self) {
        if let Some((_, desktop)) = self.now.lock().await.take() {
            let _ = desktop.session.close().await;
        }
    }

    async fn desktop(&self) -> Result<Arc<Desktop>> {
        let now = self.now.lock().await;
        Ok(now.as_ref().context("a permissão do sistema ainda não foi dada")?.1.clone())
    }

    /// O ecrã partilhado, que o PipeWire entrega pela ligação `keep`.
    pub async fn screen(&self) -> Result<Source> {
        let desktop = self.desktop().await?;
        let shared = desktop.shared.context("a partilha do ecrã não foi autorizada")?;
        // Num ecrã parado o PipeWire cala-se: repete-se a última imagem para quem chega.
        let element = format!("pipewiresrc fd=3 path={} do-timestamp=true keepalive-time=500", shared.node);
        Ok(Source { element, width: shared.width, height: shared.height, keep: Some(desktop.pipewire().await?) })
    }

    pub async fn act(&self, act: Act) -> Result<()> {
        let desktop = self.desktop().await?;
        let (portal, session) = (&desktop.portal, &desktop.session);
        match act {
            Act::Motion(dx, dy) => portal.notify_pointer_motion(session, dx.into(), dy.into(), Default::default()).await?,
            Act::Button(code, down) => portal.notify_pointer_button(session, code.into(), state(down), Default::default()).await?,
            Act::Key(code, down) => portal.notify_keyboard_keycode(session, code.into(), state(down), Default::default()).await?,
            Act::Scroll(dx, dy) if dx % 120 == 0 && dy % 120 == 0 => {
                for (axis, steps) in [(Axis::Vertical, dy / 120), (Axis::Horizontal, dx / 120)] {
                    if steps != 0 {
                        portal.notify_pointer_axis_discrete(session, axis, steps, Default::default()).await?;
                    }
                }
            }
            Act::Scroll(dx, dy) => portal.notify_pointer_axis(session, f64::from(dx) / 8.0, f64::from(dy) / 8.0, Default::default()).await?,
            Act::Point(x, y) => {
                let shared = desktop.shared.context("a partilha do ecrã não foi autorizada")?;
                portal.notify_pointer_motion_absolute(session, shared.node, x * shared.width, y * shared.height, Default::default()).await?;
            }
            Act::Text(text) if text.chars().all(on_every_keyboard) => {
                for symbol in text.chars().filter_map(keysym) {
                    for down in [true, false] {
                        portal.notify_keyboard_keysym(session, symbol, state(down), Default::default()).await?;
                    }
                }
            }
            Act::Text(text) => {
                let before = linux::lend(&text).await;
                for (code, down) in [(keys::LEFT_SHIFT, true), (keys::INSERT, true), (keys::INSERT, false), (keys::LEFT_SHIFT, false)] {
                    portal.notify_keyboard_keycode(session, code.into(), state(down), Default::default()).await?;
                }
                // Tempo para o programa ler, antes de repor o que a pessoa tinha copiado.
                tokio::time::sleep(PASTED).await;
                before.give_back().await;
            }
            Act::Enter(side, at) => {
                let (width, height) = screen_size().await.unwrap_or((1920, 1080));
                for (dx, dy) in entrance::whole(side, at, width.into(), height.into()) {
                    portal.notify_pointer_motion(session, dx, dy, Default::default()).await?;
                }
            }
            Act::EnterScreen(index, side, at) => {
                for (dx, dy) in entrance::screen(&monitors().await, index.into(), side, at) {
                    portal.notify_pointer_motion(session, dx, dy, Default::default()).await?;
                }
            }
        }
        Ok(())
    }
}

/// O sistema só escreve os símbolos que o teclado escolhido tem; acentos e outros alfabetos
/// têm de ser colados, e estes sinais são teclas mortas em vários teclados.
fn on_every_keyboard(symbol: char) -> bool {
    symbol.is_ascii() && !"~^`'\"".contains(symbol)
}

/// Símbolo X11 de um carácter.
fn keysym(symbol: char) -> Option<i32> {
    Some(match symbol {
        '\n' | '\r' => 0xFF0D,
        '\t' => 0xFF09,
        '\u{8}' => 0xFF08,
        ' '..='~' | '\u{a0}'..='\u{ff}' => symbol as i32,
        _ if symbol.is_control() => return None,
        _ => 0x0100_0000 | symbol as i32,
    })
}
