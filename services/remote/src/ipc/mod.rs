//! Conversa com o programa Bindnet, que tem a sessão iniciada: uma linha JSON por mensagem.
//! Quando ele fecha, este processo acaba.
use std::path::PathBuf;

mod tell;

use serde::Deserialize;

pub use tell::{LinkStatus, NodeStatus, Status, Tell, tell};

use crate::wire::conn::Secret;

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Ask {
    Config(Config),
    Send {
        id: String,
        node: String,
        path: PathBuf,
        name: String,
    },
    Cancel {
        id: String,
    },
    /// «Usar como monitor extra», pedido neste computador.
    Extend {
        node: String,
    },
}

#[derive(Deserialize)]
pub struct Config {
    /// Nome deste computador para os outros.
    pub name: String,
    /// Pasta privada: permissões guardadas e ficheiros recebidos.
    pub dir: PathBuf,
    pub nodes: Vec<Node>,
    /// Célula de cada monitor deste computador.
    #[serde(default)]
    pub screens: Cells,
}

/// Célula na grelha, com o monitor principal deste computador em (0, 0).
#[derive(Clone, Copy, Debug, Default, Deserialize, PartialEq)]
#[serde(default)]
pub struct Spot {
    pub x: i64,
    pub y: i64,
}

pub type Cells = std::collections::BTreeMap<String, Spot>;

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
    /// Célula de cada monitor dele, quando estão separados.
    pub screens: Cells,
    /// Célula na grelha, com este computador em (0, 0).
    pub x: i64,
    pub y: i64,
    pub clipboard: bool,
    pub adb_serial: String,
    /// Percentagem aplicada ao movimento enviado; 0 = automática.
    pub pointer_speed: u32,
    pub key: String,
    pub issuer: bool,
    pub hosts: Vec<String>,
    pub view: i64,
    /// Ecrã externo, visto deste computador: `send` (ele é um monitor meu),
    /// `receive`, `both` ou vazio.
    pub display: String,
    /// Cresce a cada «Projetar».
    pub project: i64,
    /// Lado deste ecrã onde o monitor extra deve ficar.
    pub monitor_side: String,
}

impl Node {
    pub fn controls_me(&self) -> bool {
        self.mode == "receive" || self.mode == "both"
    }

    pub fn is_mine_to_control(&self) -> bool {
        self.mode == "send" || self.mode == "both"
    }

    /// Há uma sessão que o deixa mostrar uma extensão deste ecrã.
    pub fn shows_mine(&self) -> bool {
        self.display == "send" || self.display == "both"
    }

    pub fn secret(&self) -> Option<Secret> {
        Some(Secret { id: hex(&self.id.replace('-', ""))?, key: hex(&self.key)?, issuer: self.issuer })
    }
}

fn hex<const N: usize>(text: &str) -> Option<[u8; N]> {
    let bytes: Option<Vec<u8>> = (0..text.len()).step_by(2).map(|at| u8::from_str_radix(text.get(at..at + 2)?, 16).ok()).collect();
    bytes?.try_into().ok()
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
        assert!(!node.shows_mine());
        assert!(Node { display: "send".into(), ..Node::default() }.shows_mine());
        let secret = node.secret().unwrap();
        assert_eq!((secret.id[15], secret.key[31]), (0xff, 1));
        assert!(Node { key: "zz".into(), ..node.clone() }.secret().is_none());
        assert!(matches!(serde_json::from_str(r#"{"cancel":{"id":"q"}}"#), Ok(Ask::Cancel { .. })));
    }
}
