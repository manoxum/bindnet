//! Conversa com o programa Bindnet, que tem a sessão iniciada: uma linha JSON por mensagem.
//! Quando ele fecha, este processo acaba.
use std::path::PathBuf;

use serde::{Deserialize, Serialize};

use crate::phone::Device;
use crate::wire::conn::Secret;

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Ask {
    Config(Config),
    Send { id: String, node: String, path: PathBuf, name: String },
    Cancel { id: String },
    /// «Usar como monitor extra», pedido neste computador.
    Extend { node: String },
}

#[derive(Deserialize)]
pub struct Config {
    /// Nome deste computador para os outros.
    pub name: String,
    /// Pasta privada: permissões guardadas e ficheiros recebidos.
    pub dir: PathBuf,
    pub nodes: Vec<Node>,
}

/// Um nó com acordo de controle válido, como o painel o descreve.
#[derive(Clone, Debug, Default, Deserialize, PartialEq)]
#[serde(default, rename_all = "camelCase")]
pub struct Node {
    pub id: String,
    pub name: String,
    pub mobile: bool,
    /// `send`: controlo-o; `receive`: controla-me; `both`.
    pub mode: String,
    pub screen: bool,
    pub enabled: bool,
    pub side: String,
    pub position: i64,
    pub clipboard: bool,
    pub adb_serial: String,
    pub key: String,
    pub issuer: bool,
    pub hosts: Vec<String>,
    pub view: i64,
}

impl Node {
    pub fn controls_me(&self) -> bool {
        self.mode == "receive" || self.mode == "both"
    }

    pub fn is_mine_to_control(&self) -> bool {
        self.mode == "send" || self.mode == "both"
    }

    pub fn secret(&self) -> Option<Secret> {
        Some(Secret { id: hex(&self.id.replace('-', ""))?, key: hex(&self.key)?, issuer: self.issuer })
    }
}

fn hex<const N: usize>(text: &str) -> Option<[u8; N]> {
    let bytes: Option<Vec<u8>> = (0..text.len()).step_by(2).map(|at| u8::from_str_radix(text.get(at..at + 2)?, 16).ok()).collect();
    bytes?.try_into().ok()
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Tell<'a> {
    Status(&'a Status),
    /// `offline`: falta de ligação; o ficheiro pode seguir por outro caminho.
    Transfer {
        id: &'a str,
        sent: u64,
        done: bool,
        error: String,
        offline: bool,
    },
    Received {
        node: &'a str,
        name: &'a str,
        path: PathBuf,
        size: u64,
    },
}

#[derive(Default, PartialEq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Status {
    pub host: String,
    pub os: &'static str,
    pub width: u32,
    pub height: u32,
    pub problem: String,
    pub adb_devices: Vec<Device>,
    pub nodes: std::collections::BTreeMap<String, NodeStatus>,
}

#[derive(Default, PartialEq, Serialize)]
pub struct NodeStatus {
    pub connected: bool,
    pub controlling: bool,
    pub controlled: bool,
    pub width: u32,
    pub height: u32,
    pub problem: String,
    pub links: Vec<LinkStatus>,
}

#[derive(PartialEq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct LinkStatus {
    pub name: String,
    pub kind: &'static str,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub latency_ms: Option<f64>,
    #[serde(rename = "use")]
    pub usage: &'static str,
}

pub fn tell(message: &Tell) {
    use std::io::Write;
    if let Ok(line) = serde_json::to_string(message) {
        let _ = writeln!(std::io::stdout().lock(), "{line}");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_what_the_panel_says() {
        let line = r#"{"config":{"name":"PC","dir":"/tmp","nodes":[{"id":"00112233-4455-6677-8899-aabbccddeeff","name":"B","mobile":false,
            "id2":1,"mode":"both","minutes":0,"screen":true,"state":"active","enabled":true,"side":"right","position":0,"clipboard":true,"adbSerial":"x",
            "expiresAt":null,"key":"0101010101010101010101010101010101010101010101010101010101010101","issuer":true,"hosts":["10.0.0.2"],"view":1}]}}"#;
        let Ask::Config(config) = serde_json::from_str(line).unwrap() else { panic!() };
        let node = &config.nodes[0];
        assert!(node.controls_me() && node.is_mine_to_control() && node.adb_serial == "x");
        let secret = node.secret().unwrap();
        assert_eq!((secret.id[15], secret.key[31]), (0xff, 1));
        assert!(Node { key: "zz".into(), ..node.clone() }.secret().is_none());
        assert!(matches!(serde_json::from_str(r#"{"cancel":{"id":"q"}}"#), Ok(Ask::Cancel { .. })));
    }
}
