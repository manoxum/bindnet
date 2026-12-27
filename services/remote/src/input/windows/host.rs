use std::path::PathBuf;
use std::sync::Mutex;

use anyhow::{Result, ensure};
use windows_sys::Win32::Foundation::POINT;
use windows_sys::Win32::UI::HiDpi::{DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2, SetProcessDpiAwarenessContext};
use windows_sys::Win32::UI::Input::KeyboardAndMouse::*;
use windows_sys::Win32::UI::WindowsAndMessaging::{GetCursorPos, GetSystemMetrics, SM_CXSCREEN, SM_CYSCREEN};

use super::desktop;
use crate::input::{Act, Source, keys};
use crate::wire::frames::Side;

pub struct Host {
    /// Frações de píxel por andar.
    rest: Mutex<(f64, f64)>,
}

impl Host {
    pub fn new(_: PathBuf) -> Host {
        // Sem isto as posições vinham na escala de cada ecrã.
        unsafe { SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2) };
        Host { rest: Mutex::default() }
    }

    pub fn allowed(&self, _: bool) -> bool {
        true
    }

    pub async fn open(&self, _: bool) -> Result<()> {
        Ok(())
    }

    pub async fn close(&self) {}

    pub async fn extension(&self) -> anyhow::Result<crate::input::Extension> {
        crate::input::Extension::open(std::path::Path::new("")).await
    }

    /// O ecrã principal.
    pub async fn screen(&self) -> Result<Source> {
        let (width, height) = main_screen();
        let element = "d3d11screencapturesrc show-cursor=true ! d3d11download".into();
        Ok(Source { element, width, height, keep: None })
    }

    pub async fn act(&self, act: Act) -> Result<()> {
        let area = desktop();
        match act {
            Act::Motion(dx, dy) => {
                let mut at = POINT { x: 0, y: 0 };
                unsafe { GetCursorPos(&mut at) };
                let mut rest = self.rest.lock().unwrap();
                let (x, y) = (f64::from(at.x) + f64::from(dx) + rest.0, f64::from(at.y) + f64::from(dy) + rest.1);
                *rest = (x.fract(), y.fract());
                place(x.trunc(), y.trunc())
            }
            Act::Point(x, y) => {
                let (width, height) = main_screen();
                place(x * (width - 1.0), y * (height - 1.0))
            }
            Act::Enter(side, at) | Act::EnterScreen(_, side, at) => match side {
                Side::Left => place(area.x + 2.0, area.y + at * area.height),
                Side::Right => place(area.x + area.width - 3.0, area.y + at * area.height),
                Side::Top => place(area.x + at * area.width, area.y + 2.0),
                Side::Bottom => place(area.x + at * area.width, area.y + area.height - 3.0),
            },
            Act::Button(code, down) => {
                let (flag, data) = match (code, down) {
                    (272, true) => (MOUSEEVENTF_LEFTDOWN, 0),
                    (272, false) => (MOUSEEVENTF_LEFTUP, 0),
                    (273, true) => (MOUSEEVENTF_RIGHTDOWN, 0),
                    (273, false) => (MOUSEEVENTF_RIGHTUP, 0),
                    (274, true) => (MOUSEEVENTF_MIDDLEDOWN, 0),
                    (274, false) => (MOUSEEVENTF_MIDDLEUP, 0),
                    (_, true) => (MOUSEEVENTF_XDOWN, i32::from(code != 275) + 1),
                    (_, false) => (MOUSEEVENTF_XUP, i32::from(code != 275) + 1),
                };
                send(&[mouse(0, 0, data, flag)])
            }
            Act::Scroll(dx, dy) => {
                // Aqui a roda positiva sobe.
                let wheels = [(-dy, MOUSEEVENTF_WHEEL), (dx, MOUSEEVENTF_HWHEEL)];
                send(&wheels.into_iter().filter(|(steps, _)| *steps != 0).map(|(steps, flag)| mouse(0, 0, steps, flag)).collect::<Vec<_>>())
            }
            Act::Key(code, down) => {
                let Some((scan, extended)) = keys::scan(code) else { return Ok(()) };
                let extended = if extended { KEYEVENTF_EXTENDEDKEY } else { 0 };
                send(&[key(scan, KEYEVENTF_SCANCODE | extended | if down { 0 } else { KEYEVENTF_KEYUP })])
            }
            Act::Text(text) => {
                let unit = |unit| [key(unit, KEYEVENTF_UNICODE), key(unit, KEYEVENTF_UNICODE | KEYEVENTF_KEYUP)];
                send(&text.replace('\n', "\r").encode_utf16().flat_map(unit).collect::<Vec<_>>())
            }
        }
    }
}

fn main_screen() -> (f64, f64) {
    unsafe { (GetSystemMetrics(SM_CXSCREEN).into(), GetSystemMetrics(SM_CYSCREEN).into()) }
}

/// Põe o cursor num ponto do conjunto dos ecrãs, sem a aceleração do sistema.
fn place(x: f64, y: f64) -> Result<()> {
    let area = desktop();
    let scale = |at: f64, start: f64, size: f64| (((at - start).clamp(0.0, size - 1.0) * 65536.0 + 32768.0) / size) as i32;
    send(&[mouse(scale(x, area.x, area.width), scale(y, area.y, area.height), 0, MOUSEEVENTF_MOVE | MOUSEEVENTF_ABSOLUTE | MOUSEEVENTF_VIRTUALDESK)])
}

fn mouse(dx: i32, dy: i32, data: i32, flags: u32) -> INPUT {
    INPUT { r#type: INPUT_MOUSE, Anonymous: INPUT_0 { mi: MOUSEINPUT { dx, dy, mouseData: data as _, dwFlags: flags, time: 0, dwExtraInfo: 0 } } }
}

fn key(scan: u16, flags: u32) -> INPUT {
    INPUT { r#type: INPUT_KEYBOARD, Anonymous: INPUT_0 { ki: KEYBDINPUT { wVk: 0, wScan: scan, dwFlags: flags, time: 0, dwExtraInfo: 0 } } }
}

fn send(inputs: &[INPUT]) -> Result<()> {
    let sent = unsafe { SendInput(inputs.len() as u32, inputs.as_ptr(), size_of::<INPUT>() as i32) };
    ensure!(sent as usize == inputs.len(), "o Windows recusou (ecrã bloqueado ou janela de administrador)");
    Ok(())
}
