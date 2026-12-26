//! Agente de controle remoto do Bindnet. É lançado pelo programa de computador, que lhe dá os
//! acordos válidos pela entrada e lê o estado pela saída. Ver SoT/remote-control.md.
mod bulk;
mod clipboard;
mod files;
mod hub;
mod input;
mod ipc;
mod link;
mod net;
mod phone;
mod screen;
mod wire;

use tokio::io::{AsyncBufReadExt, BufReader};
use tokio::sync::mpsc::unbounded_channel;

use hub::{Event, Hub};
use ipc::Ask;

// Um só fio: nada espera por trancas, e a memória fica pequena.
#[tokio::main(flavor = "current_thread")]
async fn main() -> anyhow::Result<()> {
    tokio::task::LocalSet::new().run_until(serve()).await
}

async fn serve() -> anyhow::Result<()> {
    let mut lines = BufReader::new(tokio::io::stdin()).lines();
    // Sem configuração não há nada a fazer.
    let first = loop {
        match lines.next_line().await?.as_deref().map(serde_json::from_str) {
            Some(Ok(Ask::Config(config))) => break config,
            Some(_) => {}
            None => return Ok(()),
        }
    };
    let (events, waiting) = unbounded_channel();
    let hub = Hub::start(first, events.clone()).await?;
    let read = async {
        while let Ok(Some(line)) = lines.next_line().await {
            match serde_json::from_str(&line) {
                Ok(ask) => drop(events.send(Event::Ask(ask))),
                Err(problem) => eprintln!("pedido inválido: {problem}"),
            }
        }
    };
    tokio::select! { _ = hub.run(waiting) => {}, _ = read => {} }
    Ok(())
}
