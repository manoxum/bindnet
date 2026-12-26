//! No Wayland, um programa sem janela só chega à área de transferência pelo XWayland, que o
//! sistema mantém igual (`xclip`); o `wl-clipboard` é a segunda escolha.
use std::process::Stdio;
use std::time::Duration;

use tokio::io::AsyncWriteExt;
use tokio::process::Command;
use tokio::time::timeout;

use crate::phone::adb::command;
use crate::wire::frames::MAX_CLIPBOARD;

const PATIENCE: Duration = Duration::from_secs(2);
const TEXT: &str = "UTF8_STRING";
/// O que se guarda para repor, do mais específico para o mais simples.
const KINDS: [&str; 4] = ["x-special/gnome-copied-files", "text/uri-list", "image/png", TEXT];

/// `clipboard` é o que se copiou; `primary` o que está selecionado, que os terminais colam.
fn tools(selection: &str, write: bool, kind: &str) -> [Command; 2] {
    let (mut x11, mut wayland) = (command("xclip"), command(if write { "wl-copy" } else { "wl-paste" }));
    x11.args(["-selection", selection, if write { "-i" } else { "-o" }, "-t", kind]);
    wayland.args(["--type", if kind == TEXT { "text/plain;charset=utf-8" } else { kind }]);
    if !write {
        wayland.arg("--no-newline");
    }
    if selection == "primary" {
        wayland.arg("--primary");
    }
    [x11, wayland]
}

async fn get(kind: &str) -> Option<Vec<u8>> {
    for mut tool in tools("clipboard", false, kind) {
        if let Ok(Ok(done)) = timeout(PATIENCE, tool.output()).await
            && done.status.success()
        {
            return Some(done.stdout).filter(|data| !data.is_empty());
        }
    }
    None
}

async fn put(selection: &str, kind: &str, data: &[u8]) {
    for mut tool in tools(selection, true, kind) {
        // Fica a servir o conteúdo até outro programa copiar: não pode morrer connosco.
        let Ok(mut child) = tool.stdin(Stdio::piped()).stdout(Stdio::null()).kill_on_drop(false).spawn() else { continue };
        let Some(mut input) = child.stdin.take() else { continue };
        let written = input.write_all(data).await;
        drop(input);
        if written.is_ok() && matches!(timeout(PATIENCE, child.wait()).await, Ok(Ok(status)) if status.success()) {
            return;
        }
    }
}

/// `None` se está vazia, não é texto ou é grande demais.
pub async fn read() -> Option<String> {
    get(TEXT).await.and_then(|data| String::from_utf8(data).ok()).filter(|text| text.len() <= MAX_CLIPBOARD)
}

pub async fn write(text: &str) {
    put("clipboard", TEXT, text.as_bytes()).await;
}

/// O que a pessoa tinha copiado, enquanto se usa a área de transferência para escrever.
pub struct Loan(Option<(&'static str, Vec<u8>)>);

pub async fn lend(text: &str) -> Loan {
    let offered = get("TARGETS").await.map(|list| String::from_utf8_lossy(&list).into_owned()).unwrap_or_default();
    let mut before = None;
    if let Some(kind) = KINDS.into_iter().find(|kind| offered.lines().any(|line| line == *kind)) {
        before = get(kind).await.map(|data| (kind, data));
    }
    tokio::join!(put("primary", TEXT, text.as_bytes()), put("clipboard", TEXT, text.as_bytes()));
    Loan(before)
}

impl Loan {
    pub async fn give_back(self) {
        if let Some((kind, data)) = self.0 {
            put("clipboard", kind, &data).await;
        }
    }
}
