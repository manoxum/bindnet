//! O celular vê um teclado, um rato e um ecrã tátil ligados por cabo: o comando `hid` do
//! Android cria-os sem root nem app.
use std::fmt::Write;

use crate::input::{Act, keys};
use crate::wire::frames::Side;

const INPUTS: u8 = 1;
const TOUCH: u8 = 2;

/// Teclado (relatório 1), rato (2) e teclas de multimédia (3).
#[rustfmt::skip]
const INPUTS_MAP: &[u8] = &[
    0x05, 0x01, 0x09, 0x06, 0xA1, 0x01, 0x85, 0x01,
    0x05, 0x07, 0x19, 0xE0, 0x29, 0xE7, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x08, 0x81, 0x02,
    0x95, 0x01, 0x75, 0x08, 0x81, 0x01,
    0x95, 0x06, 0x75, 0x08, 0x15, 0x00, 0x26, 0xFF, 0x00, 0x05, 0x07, 0x19, 0x00, 0x2A, 0xFF, 0x00, 0x81, 0x00,
    0xC0,
    0x05, 0x01, 0x09, 0x02, 0xA1, 0x01, 0x85, 0x02, 0x09, 0x01, 0xA1, 0x00,
    0x05, 0x09, 0x19, 0x01, 0x29, 0x05, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x05, 0x81, 0x02,
    0x75, 0x03, 0x95, 0x01, 0x81, 0x01,
    0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x16, 0x01, 0x80, 0x26, 0xFF, 0x7F, 0x75, 0x10, 0x95, 0x02, 0x81, 0x06,
    0x09, 0x38, 0x15, 0x81, 0x25, 0x7F, 0x75, 0x08, 0x95, 0x01, 0x81, 0x06,
    0x05, 0x0C, 0x0A, 0x38, 0x02, 0x81, 0x06,
    0xC0, 0xC0,
    0x05, 0x0C, 0x09, 0x01, 0xA1, 0x01, 0x85, 0x03,
    0x15, 0x00, 0x26, 0xFF, 0x03, 0x19, 0x00, 0x2A, 0xFF, 0x03, 0x75, 0x10, 0x95, 0x01, 0x81, 0x00,
    0xC0,
];

/// Um dedo, de 0 a 32767 em cada eixo do ecrã ao alto. Sem o número do contacto o Android
/// tomava-o por um touchpad.
#[rustfmt::skip]
const TOUCH_MAP: &[u8] = &[
    0x05, 0x0D, 0x09, 0x04, 0xA1, 0x01, 0x85, 0x01, 0x09, 0x22, 0xA1, 0x02,
    0x09, 0x42, 0x09, 0x32, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x02, 0x81, 0x02,
    0x95, 0x06, 0x81, 0x03,
    0x09, 0x51, 0x25, 0x01, 0x75, 0x08, 0x95, 0x01, 0x81, 0x02,
    0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x26, 0xFF, 0x7F, 0x75, 0x10, 0x95, 0x02, 0x81, 0x02,
    0xC0,
    0x05, 0x0D, 0x09, 0x54, 0x25, 0x01, 0x75, 0x08, 0x95, 0x01, 0x81, 0x02,
    0xC0,
];

/// Acima desta velocidade o Android triplica o movimento; a entrada vai sempre depressa.
const FAST_GAIN: f64 = 3.0;

#[derive(Default)]
pub struct Hid {
    mods: u8,
    keys: Vec<u8>,
    buttons: u8,
    /// Restos de roda abaixo de um passo.
    wheel: (i32, i32),
    /// Restos de movimento abaixo de um ponto (velocidades baixas).
    rest: (f64, f64),
    /// Último ponto mostrado na janela: enquanto existir, o botão esquerdo é um dedo.
    finger: Option<(f64, f64)>,
    touching: bool,
    pub width: f64,
    pub height: f64,
    pub turns: u8,
}

fn list(bytes: &[u8]) -> String {
    bytes.iter().map(u8::to_string).collect::<Vec<_>>().join(",")
}

fn report(out: &mut String, device: u8, bytes: &[u8]) {
    let _ = writeln!(out, r#"{{"id":{device},"command":"report","report":[{}]}}"#, list(bytes));
}

/// Primeiras linhas: ligar os aparelhos.
pub fn register() -> String {
    let device = |id, name, product, map| {
        format!(r#"{{"id":{id},"command":"register","name":"Bindnet {name}","vid":4617,"pid":{product},"bus":"usb","descriptor":[{}]}}"#, list(map)) + "\n"
    };
    device(INPUTS, "teclado e rato", 16961, INPUTS_MAP) + &device(TOUCH, "ecra", 16962, TOUCH_MAP)
}

impl Hid {
    pub fn lines(&mut self, act: Act) -> String {
        let mut out = String::new();
        match act {
            Act::Motion(dx, dy) => {
                self.lift(&mut out);
                self.finger = None;
                let (x, y) = (self.rest.0 + f64::from(dx), self.rest.1 + f64::from(dy));
                self.rest = (x.fract(), y.fract());
                self.mouse(&mut out, x.trunc() as i32, y.trunc() as i32, 0, 0);
            }
            Act::Enter(side, at) | Act::EnterScreen(_, side, at) => {
                self.finger = None;
                self.enter(&mut out, side, at);
            }
            Act::Point(x, y) => {
                self.finger = Some(self.upright(x, y));
                if self.touching {
                    self.touch(&mut out);
                }
            }
            Act::Button(keys::LEFT_BUTTON, down) if self.finger.is_some() => {
                self.touching = down;
                self.touch(&mut out);
            }
            Act::Button(code, down) => {
                let bit = 1 << (code.saturating_sub(keys::LEFT_BUTTON)).min(4);
                self.buttons = if down { self.buttons | bit } else { self.buttons & !bit };
                self.mouse(&mut out, 0, 0, 0, 0);
            }
            Act::Scroll(dx, dy) => {
                self.wheel = (self.wheel.0 + dx, self.wheel.1 + dy);
                let (x, y) = (self.wheel.0 / 120, self.wheel.1 / 120);
                self.wheel = (self.wheel.0 % 120, self.wheel.1 % 120);
                if (x, y) != (0, 0) {
                    self.mouse(&mut out, 0, 0, -y, x);
                }
            }
            Act::Key(code, down) => self.key(&mut out, code, down),
            // Texto solto não tem teclas: vai pelo `input text` do Android.
            Act::Text(_) => {}
        }
        out
    }

    fn lift(&mut self, out: &mut String) {
        if self.touching {
            self.touching = false;
            self.touch(out);
        }
    }

    fn touch(&self, out: &mut String) {
        let (x, y) = self.finger.unwrap_or_default();
        let [x, y] = [x, y].map(|at| ((at.clamp(0.0, 1.0) * 32767.0) as u16).to_le_bytes());
        report(out, TOUCH, &[1, if self.touching { 3 } else { 0 }, 0, x[0], x[1], y[0], y[1], 1]);
    }

    /// Do ecrã como se vê para o ecrã ao alto, que é o que o tátil conhece.
    fn upright(&self, x: f64, y: f64) -> (f64, f64) {
        match self.turns {
            1 => (1.0 - y, x),
            2 => (1.0 - x, 1.0 - y),
            3 => (y, 1.0 - x),
            _ => (x, y),
        }
    }

    fn mouse(&self, out: &mut String, dx: i32, dy: i32, wheel: i32, pan: i32) {
        let [x, y] = [dx, dy].map(|move_| (move_.clamp(-32767, 32767) as i16).to_le_bytes());
        let [wheel, pan] = [wheel, pan].map(|steps| steps.clamp(-127, 127) as i8 as u8);
        report(out, INPUTS, &[2, self.buttons, x[0], x[1], y[0], y[1], wheel, pan]);
    }

    fn enter(&self, out: &mut String, side: Side, at: f64) {
        let x = if side == Side::Right { 1 } else { -1 };
        let y = if side == Side::Bottom { 1 } else { -1 };
        for _ in 0..3 {
            self.mouse(out, x * 5000, y * 5000, 0, 0);
        }
        let along = |size: f64| (at * size / FAST_GAIN).round() as i32;
        let (dx, dy) = if side.vertical() { (-x, along(self.height)) } else { (along(self.width), -y) };
        self.mouse(out, dx, dy, 0, 0);
    }

    fn key(&mut self, out: &mut String, code: u16, down: bool) {
        if let Some(usage) = keys::consumer(code) {
            let [low, high] = if down { usage.to_le_bytes() } else { [0, 0] };
            return report(out, INPUTS, &[3, low, high]);
        }
        let Some(usage) = keys::hid(code) else { return };
        if usage >= 0xE0 {
            let bit = 1 << (usage - 0xE0);
            self.mods = if down { self.mods | bit } else { self.mods & !bit };
        } else {
            self.keys.retain(|key| *key != usage);
            if down && self.keys.len() < 6 {
                self.keys.push(usage);
            }
        }
        let mut bytes = vec![1, self.mods, 0];
        bytes.extend(&self.keys);
        bytes.resize(9, 0);
        report(out, INPUTS, &bytes);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keys_mouse_and_finger() {
        let mut hid = Hid { width: 1080.0, height: 2400.0, ..Hid::default() };
        hid.lines(Act::Key(42, true));
        assert_eq!(hid.lines(Act::Key(30, true)), "{\"id\":1,\"command\":\"report\",\"report\":[1,2,0,4,0,0,0,0,0]}\n");
        assert_eq!(hid.lines(Act::Motion(-2.0, 300.0)), "{\"id\":1,\"command\":\"report\",\"report\":[2,0,254,255,44,1,0,0]}\n");
        assert_eq!(hid.lines(Act::Scroll(0, 60)), "");
        assert!(hid.lines(Act::Scroll(0, 60)).contains("[2,0,0,0,0,0,255,0]"));
        // Na janela, o botão esquerdo é um dedo no ponto mostrado.
        assert_eq!(hid.lines(Act::Point(1.0, 0.0)), "");
        assert!(hid.lines(Act::Button(272, true)).contains("\"id\":2,\"command\":\"report\",\"report\":[1,3,0,255,127,0,0,1]"));
        assert!(hid.lines(Act::Button(272, false)).contains("[1,0,0,255,127,0,0,1]"));
        for line in register().lines() {
            serde_json::from_str::<serde_json::Value>(line).unwrap();
        }
    }
}
