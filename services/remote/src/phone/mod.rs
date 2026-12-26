//! Celular controlado por adb: cabo USB ou depuração sem fios.
pub mod adb;
mod gain;
mod hid;

pub use adb::Device;
pub use gain::Gain;

use std::process::Stdio;
use std::time::Duration;

use anyhow::{Context, Result};
use tokio::io::AsyncWriteExt;
use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender, unbounded_channel};
use tokio::task::AbortHandle;
use tokio::time::{interval, sleep};

use crate::input::{Act, next_act};
use hid::Hid;

/// De quanto em quanto se confirma se o celular foi rodado.
const LOOK_AGAIN: Duration = Duration::from_secs(3);

/// Tamanho do ecrã como está agora; `None` enquanto não responde.
pub type Screen = Option<(u32, u32)>;

pub struct Phone {
    pub serial: String,
    pub acts: UnboundedSender<Act>,
    task: AbortHandle,
}

impl Phone {
    /// Liga ao celular e volta a ligar se cair, até ser largado.
    pub fn attach(serial: String, screen: impl Fn(Screen) + Send + Sync + 'static) -> Phone {
        let (acts, mut waiting) = unbounded_channel();
        let target = serial.clone();
        let task = tokio::spawn(async move {
            loop {
                let _ = serve(&target, &mut waiting, &screen).await;
                screen(None);
                sleep(Duration::from_secs(5)).await;
            }
        });
        Phone { serial, acts, task: task.abort_handle() }
    }
}

impl Drop for Phone {
    fn drop(&mut self) {
        self.task.abort();
    }
}

async fn serve(serial: &str, acts: &mut UnboundedReceiver<Act>, screen: &impl Fn(Screen)) -> Result<()> {
    adb::open_way_back(serial).await;
    let mut shell = adb::on(serial, &["shell", "hid", "-"]).stdin(Stdio::piped()).stdout(Stdio::null()).spawn()?;
    let mut keyboard = shell.stdin.take().context("sem entrada")?;
    keyboard.write_all(hid::register().as_bytes()).await?;
    let mut hid = Hid::default();
    let mut looks = interval(LOOK_AGAIN);
    let mut known = None;
    let mut spare = None;
    let mut used = true;
    loop {
        tokio::select! {
            biased;
            act = next_act(acts, &mut spare) => {
                used = true;
                match act.context("já não é preciso")? {
                    Act::Text(text) => type_text(serial, &text).await,
                    act => keyboard.write_all(hid.lines(act).as_bytes()).await?,
                }
            }
            _ = shell.wait() => anyhow::bail!("o comando hid terminou"),
            // Parado, não se acorda o celular.
            _ = looks.tick(), if used => {
                used = false;
                let now = adb::screen(serial).await?;
                if known != Some(now) {
                    known = Some(now);
                    let (width, height, turns) = now;
                    let (width, height) = if turns % 2 == 1 { (height, width) } else { (width, height) };
                    (hid.width, hid.height, hid.turns) = (width.into(), height.into(), turns);
                    screen(Some((width, height)));
                }
            }
        }
    }
}

/// O `input text` só conhece ASCII; o resto perde-se.
async fn type_text(serial: &str, text: &str) {
    let plain: String = text.chars().filter(|c| (' '..='~').contains(c)).collect();
    if !plain.is_empty() {
        let quoted = format!("'{}'", plain.replace('\'', r"'\''").replace(' ', "%s"));
        let _ = adb::output(serial, &["shell", "input", "text", &quoted]).await;
    }
}
