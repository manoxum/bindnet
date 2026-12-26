use std::path::PathBuf;
use std::process::Stdio;
use std::time::Duration;

use anyhow::{Context, Result, ensure};
use tokio::io::AsyncReadExt;
use tokio::process::{Child, Command};
use tokio::sync::mpsc::UnboundedSender;
use tokio::time::sleep;

use crate::net::PORT;

#[derive(Clone, Debug, PartialEq, serde::Serialize)]
pub struct Device {
    pub serial: String,
    pub model: String,
}

pub fn program() -> PathBuf {
    let home = std::env::var_os("HOME").or_else(|| std::env::var_os("LOCALAPPDATA")).map(PathBuf::from).unwrap_or_default();
    let known = ["Android/Sdk/platform-tools/adb", "Library/Android/sdk/platform-tools/adb", "Android/Sdk/platform-tools/adb.exe"];
    known.iter().map(|path| home.join(path)).find(|path| path.exists()).unwrap_or_else(|| "adb".into())
}

/// Um comando que morre com quem o lançou.
pub fn command(program: impl AsRef<std::ffi::OsStr>) -> Command {
    let mut command = Command::new(program);
    command.kill_on_drop(true).stdin(Stdio::null()).stdout(Stdio::piped()).stderr(Stdio::null());
    #[cfg(windows)]
    command.creation_flags(0x0800_0000); // sem janela de consola
    command
}

pub fn on(serial: &str, args: &[&str]) -> Command {
    let mut adb = command(program());
    adb.args(["-s", serial]).args(args);
    adb
}

pub async fn output(serial: &str, args: &[&str]) -> Result<String> {
    let done = on(serial, args).output().await.context("o adb não está instalado")?;
    ensure!(done.status.success(), "o celular não respondeu por adb");
    Ok(String::from_utf8_lossy(&done.stdout).into_owned())
}

/// Avisa sempre que um celular é ligado ou retirado. Não gasta nada entre mudanças.
pub async fn watch(devices: UnboundedSender<Vec<Device>>) {
    loop {
        if let Ok(mut adb) = command(program()).args(["track-devices", "-l"]).spawn() {
            let _ = follow(&mut adb, &devices).await;
            let _ = devices.send(vec![]);
        }
        sleep(Duration::from_secs(10)).await;
    }
}

async fn follow(adb: &mut Child, devices: &UnboundedSender<Vec<Device>>) -> Result<()> {
    let mut out = adb.stdout.take().context("sem saída")?;
    loop {
        let mut size = [0; 4];
        out.read_exact(&mut size).await?;
        let mut list = vec![0; usize::from_str_radix(std::str::from_utf8(&size)?, 16)?];
        out.read_exact(&mut list).await?;
        devices.send(parse(&String::from_utf8_lossy(&list)))?;
    }
}

/// Só os autorizados: «série  device usb:… model:T774H …».
fn parse(list: &str) -> Vec<Device> {
    let line = |line: &str| {
        let mut words = line.split_whitespace();
        let (serial, state) = (words.next()?, words.next()?);
        let model = words.find_map(|word| word.strip_prefix("model:")).unwrap_or(serial).replace('_', " ");
        (state == "device").then(|| Device { serial: serial.into(), model })
    };
    list.lines().filter_map(line).collect()
}

/// O app do celular passa a chegar a este computador pelo cabo.
pub async fn open_way_back(serial: &str) {
    let port = format!("tcp:{PORT}");
    let _ = output(serial, &["reverse", &port, &port]).await;
}

/// Tamanho do ecrã ao alto e quantos quartos de volta está rodado.
pub async fn screen(serial: &str) -> Result<(u32, u32, u8)> {
    let text = output(serial, &["shell", "wm size; dumpsys window displays | grep -m1 -o 'mCurrentRotation=[A-Z_0-9]*'"]).await?;
    parse_screen(&text).context("o celular não disse o tamanho do ecrã")
}

fn parse_screen(text: &str) -> Option<(u32, u32, u8)> {
    // «Override size» vem depois de «Physical size» e é a que conta.
    let size = text.lines().rev().find_map(|line| line.split_once("size: "))?.1;
    let (width, height) = size.trim().split_once('x')?;
    let turned = text.lines().find_map(|line| line.strip_prefix("mCurrentRotation=")).unwrap_or("0");
    let turns = match turned.trim().trim_start_matches("ROTATION_") {
        "90" | "1" => 1,
        "180" | "2" => 2,
        "270" | "3" => 3,
        _ => 0,
    };
    Some((width.parse().ok()?, height.parse().ok()?, turns))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_what_adb_says() {
        let list = "a6f63b0                device usb:3-4 product:T774H model:T774H device:Richland transport_id:1\nx unauthorized usb:1\n";
        assert_eq!(parse(list), [Device { serial: "a6f63b0".into(), model: "T774H".into() }]);
        assert_eq!(parse_screen("Physical size: 1080x2400\nmCurrentRotation=ROTATION_90\n"), Some((1080, 2400, 1)));
        assert_eq!(parse_screen("Physical size: 1080x2400\nOverride size: 720x1600\nmCurrentRotation=0"), Some((720, 1600, 0)));
        assert_eq!(parse_screen("error"), None);
    }
}

/// Abre o app no celular, à espera de ser monitor extra.
/// Sem número de série, o adb escolhe o único aparelho que houver.
pub async fn open_monitor(serial: String) {
    let start = ["shell", "am", "start", "-n", "com.bindnet.node/.MainActivity", "--ez", "monitor", "true"];
    let mut adb = if serial.is_empty() { command(program()) } else { on(&serial, &[]) };
    let _ = adb.args(start).status().await;
}
