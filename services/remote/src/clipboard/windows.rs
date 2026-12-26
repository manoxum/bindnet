use std::process::Stdio;
use std::time::Duration;

use tokio::io::AsyncWriteExt;
use tokio::process::Command;
use tokio::time::timeout;

use crate::phone::adb::command;
use crate::wire::frames::MAX_CLIPBOARD;

const PATIENCE: Duration = Duration::from_secs(4);

fn powershell(script: &str) -> Command {
    let mut tool = command("powershell");
    tool.args(["-NoProfile", "-Command", script]);
    tool
}

/// `None` se está vazia, não é texto ou é grande demais.
pub async fn read() -> Option<String> {
    let mut tool = powershell("[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);[Console]::Out.Write((Get-Clipboard -Raw))");
    let done = timeout(PATIENCE, tool.output()).await.ok()?.ok()?;
    String::from_utf8(done.stdout).ok().filter(|text| !text.is_empty() && text.len() <= MAX_CLIPBOARD)
}

pub async fn write(text: &str) {
    let mut tool = powershell("[Console]::InputEncoding=[Text.UTF8Encoding]::new($false);Set-Clipboard -Value ([Console]::In.ReadToEnd())");
    let Ok(mut child) = tool.stdin(Stdio::piped()).stdout(Stdio::null()).spawn() else { return };
    if let Some(mut input) = child.stdin.take() {
        let _ = input.write_all(text.as_bytes()).await;
    }
    let _ = timeout(PATIENCE, child.wait()).await;
}
