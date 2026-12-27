//! O que o agente conta ao programa Bindnet.
use std::path::PathBuf;

use serde::Serialize;

use crate::phone::Device;
use crate::wire::messages::Monitor;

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
    /// Monitores deste computador.
    pub screens: Vec<Monitor>,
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
    pub screens: Vec<Monitor>,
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
