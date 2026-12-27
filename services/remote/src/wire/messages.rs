//! Conteúdos em JSON.
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct Greeting {
    pub name: String,
    pub os: String,
    pub width: u32,
    pub height: u32,
    /// Aceita ser controlado por este nó agora.
    pub accepts: bool,
    pub addresses: Vec<String>,
    pub bluetooth: String,
    /// Os monitores, quando são mais do que um: cada um pode ter a sua célula.
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub screens: Vec<Monitor>,
}

/// Um monitor, físico ou virtual, em píxeis lógicos do ambiente de trabalho.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Monitor {
    pub name: String,
    pub x: i32,
    pub y: i32,
    pub width: u32,
    pub height: u32,
    pub primary: bool,
}

#[derive(Clone, Copy, Debug, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct ViewRequest {
    pub width: u32,
    pub fps: u32,
    pub audio: bool,
    /// Altura do aparelho que vê; só conta com `extend`.
    pub height: u32,
    /// Em vez do ecrã principal, um monitor virtual novo com o tamanho de quem vê.
    pub extend: bool,
}

impl ViewRequest {
    /// Tamanho do monitor virtual, em píxeis pares e dentro do que se codifica bem.
    pub fn monitor(&self) -> (u32, u32) {
        let width = self.width.clamp(640, 3840);
        let height = if self.height == 0 { width * 9 / 16 } else { self.height };
        (width & !1, height.clamp(360, 2400) & !1)
    }
}

#[derive(Clone, Debug, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct ViewInfo {
    pub width: u32,
    pub height: u32,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub error: String,
}

/// Serve OFFER, ANSWER e END.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct FileNotice {
    pub id: u32,
    pub name: String,
    pub size: u64,
    pub error: String,
}

pub fn encode<T: Serialize>(value: &T) -> Vec<u8> {
    serde_json::to_vec(value).unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn monitor_size_follows_the_viewer() {
        let phone = ViewRequest { width: 1920, height: 864, extend: true, ..ViewRequest::default() };
        assert_eq!(phone.monitor(), (1920, 864));
        // Um aparelho que não diga a altura fica em 16:9.
        let old: ViewRequest = serde_json::from_str(r#"{"width":1280,"fps":30,"audio":true}"#).unwrap();
        assert_eq!((old.extend, old.monitor()), (false, (1280, 720)));
    }
}
