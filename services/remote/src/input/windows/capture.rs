use std::sync::Mutex;

use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender};
use windows_sys::Win32::Foundation::{LPARAM, LRESULT, POINT, WPARAM};
use windows_sys::Win32::UI::WindowsAndMessaging::*;

use super::desktop;
use crate::input::{Grab, Input, keys};
use crate::wire::frames::Side;

/// O Windows chama os ganchos sem contexto: o estado tem de ser global.
static NOW: Mutex<Option<State>> = Mutex::new(None);

struct State {
    inputs: UnboundedSender<Input>,
    edges: Vec<Side>,
    suspended: bool,
    active: bool,
}

pub async fn capture(mut requests: UnboundedReceiver<Grab>, inputs: UnboundedSender<Input>) {
    let _ = inputs.send(Input::Screen(desktop()));
    *NOW.lock().unwrap() = Some(State { inputs, edges: vec![], suspended: false, active: false });
    let mut hooked = false;
    while let Some(request) = requests.recv().await {
        // Só com bordas em uso é que os gestos passam por aqui.
        if !hooked && matches!(&request, Grab::Edges(edges) if !edges.is_empty()) {
            hooked = true;
            std::thread::spawn(hook);
        }
        let mut now = NOW.lock().unwrap();
        let Some(state) = now.as_mut() else { return };
        match request {
            Grab::Edges(edges) => {
                state.edges = edges;
                let _ = state.inputs.send(Input::Screen(desktop()));
            }
            Grab::Suspend(on) => state.suspended = on,
            Grab::Release(at) => {
                state.active = false;
                // O gancho do rato volta a correr com esta chamada: primeiro larga-se a tranca.
                drop(now);
                if let Some((x, y)) = at {
                    unsafe { SetCursorPos(x as i32, y as i32) };
                }
            }
        }
    }
}

/// Os ganchos vivem no fio que os pôs, que tem de atender mensagens.
fn hook() {
    unsafe {
        let hooks =
            [SetWindowsHookExW(WH_MOUSE_LL, Some(on_mouse), std::ptr::null_mut(), 0), SetWindowsHookExW(WH_KEYBOARD_LL, Some(on_key), std::ptr::null_mut(), 0)];
        if hooks.iter().any(|hook| hook.is_null()) {
            if let Some(state) = NOW.lock().unwrap().as_ref() {
                let _ = state.inputs.send(Input::Problem("O Windows não deixou captar o rato e o teclado.".into()));
            }
            return;
        }
        let mut message = std::mem::zeroed();
        while GetMessageW(&mut message, std::ptr::null_mut(), 0, 0) > 0 {}
    }
}

const SWALLOW: LRESULT = 1;

unsafe extern "system" fn on_mouse(code: i32, message: WPARAM, data: LPARAM) -> LRESULT {
    let event = unsafe { &*(data as *const MSLLHOOKSTRUCT) };
    // O que outro nó injeta aqui não volta a sair.
    if code >= 0 && event.flags & LLMHF_INJECTED == 0 && mouse(message as u32, event) {
        return SWALLOW;
    }
    unsafe { CallNextHookEx(std::ptr::null_mut(), code, message, data) }
}

fn mouse(message: u32, event: &MSLLHOOKSTRUCT) -> bool {
    let mut now = NOW.lock().unwrap();
    let Some(state) = now.as_mut() else { return false };
    let high = (event.mouseData >> 16) as i16;
    if !state.active {
        if message != WM_MOUSEMOVE || state.suspended {
            return false;
        }
        // O ponto vem por cortar: para lá do ecrã é um empurrão à borda.
        let (area, x, y) = (desktop(), f64::from(event.pt.x), f64::from(event.pt.y));
        let pushed = |side: &Side| match side {
            Side::Left => x < area.x,
            Side::Right => x >= area.x + area.width,
            Side::Top => y < area.y,
            Side::Bottom => y >= area.y + area.height,
        };
        let Some(&side) = state.edges.iter().find(|side| pushed(side)) else { return false };
        state.active = true;
        let _ = state.inputs.send(Input::Activated { side, x, y });
        return true;
    }
    let extra = if high == 1 { 275 } else { 276 };
    let input = match message {
        WM_MOUSEMOVE => {
            // O cursor não sai do sítio: a diferença é o movimento.
            let mut at = POINT { x: 0, y: 0 };
            unsafe { GetCursorPos(&mut at) };
            Input::Motion((event.pt.x - at.x) as f32, (event.pt.y - at.y) as f32)
        }
        WM_LBUTTONDOWN | WM_LBUTTONUP => Input::Button(272, message == WM_LBUTTONDOWN),
        WM_RBUTTONDOWN | WM_RBUTTONUP => Input::Button(273, message == WM_RBUTTONDOWN),
        WM_MBUTTONDOWN | WM_MBUTTONUP => Input::Button(274, message == WM_MBUTTONDOWN),
        WM_XBUTTONDOWN | WM_XBUTTONUP => Input::Button(extra, message == WM_XBUTTONDOWN),
        WM_MOUSEWHEEL => Input::Scroll(0, -i32::from(high)),
        WM_MOUSEHWHEEL => Input::Scroll(high.into(), 0),
        _ => return true,
    };
    let _ = state.inputs.send(input);
    true
}

unsafe extern "system" fn on_key(code: i32, message: WPARAM, data: LPARAM) -> LRESULT {
    let event = unsafe { &*(data as *const KBDLLHOOKSTRUCT) };
    if code >= 0
        && event.flags & LLKHF_INJECTED == 0
        && let Some(state) = NOW.lock().unwrap().as_ref().filter(|state| state.active)
    {
        if let Some(key) = keys::from_scan(event.scanCode as u16, event.flags & LLKHF_EXTENDED != 0) {
            let _ = state.inputs.send(Input::Key(key, event.flags & LLKHF_UP == 0));
        }
        return SWALLOW;
    }
    unsafe { CallNextHookEx(std::ptr::null_mut(), code, message, data) }
}
