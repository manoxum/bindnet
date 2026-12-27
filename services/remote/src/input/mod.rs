//! Rato e teclado deste computador: capturar os que saem, injetar os que chegam. As teclas
//! e botões usam sempre os códigos evdev do Linux.
pub mod edge;
pub mod grid;
pub mod held;
pub mod keys;
#[cfg(target_os = "linux")]
#[path = "portal/mod.rs"]
mod system;
#[cfg(windows)]
#[path = "windows/mod.rs"]
mod system;
#[cfg(not(any(target_os = "linux", windows)))]
#[path = "unsupported.rs"]
mod system;

pub use system::{Extension, Host, apply_layout, capture, monitors, screen_size};

use std::sync::Arc;

use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender};

use crate::wire::frames::Side;
use edge::Area;

/// O que a captura conta.
#[derive(Debug)]
#[cfg_attr(not(target_os = "linux"), allow(dead_code))]
pub enum Input {
    /// O cursor empurrou uma borda, neste ponto; a partir daqui tudo vem para nós.
    Activated {
        side: Side,
        x: f64,
        y: f64,
    },
    /// O sistema devolveu o rato por sua conta.
    Deactivated,
    /// Ecrãs deste computador, no total.
    Screen(Area),
    Motion(f32, f32),
    Button(u16, bool),
    /// 120 por passo; positivo desce ou vai para a direita.
    Scroll(i32, i32),
    Key(u16, bool),
    /// A captura não está disponível; texto para a pessoa. Vazio: voltou a funcionar.
    Problem(String),
}

/// O que se pede à captura.
#[derive(Debug, PartialEq)]
pub enum Grab {
    /// Bordas que levam a algum lado.
    Edges(Vec<Side>),
    /// Devolve o rato, com o cursor neste ponto.
    Release(Option<(f64, f64)>),
    /// Enquanto este computador é controlado, as bordas não contam.
    Suspend(bool),
}

/// O que se faz no ecrã controlado, seja este computador ou um celular por adb.
#[derive(Clone, Debug, PartialEq)]
pub enum Act {
    /// Põe o cursor junto a uma borda, na posição 0 a 1.
    Enter(Side, f64),
    /// O mesmo, num dos monitores anunciados.
    EnterScreen(u8, Side, f64),
    Motion(f32, f32),
    /// Posição no ecrã visto, de 0 a 1.
    Point(f64, f64),
    Button(u16, bool),
    Scroll(i32, i32),
    Key(u16, bool),
    Text(String),
}

/// Ligação que o processo de captura do ecrã tem de herdar.
#[cfg(target_os = "linux")]
pub type Keep = Option<std::os::fd::OwnedFd>;
#[cfg(not(target_os = "linux"))]
pub type Keep = Option<()>;

/// De onde o GStreamer tira a imagem deste computador.
pub struct Source {
    pub element: String,
    pub width: f64,
    pub height: f64,
    pub keep: Keep,
}

/// Tira o próximo gesto, juntando os movimentos e o texto que já estejam à espera.
pub async fn next_act(acts: &mut UnboundedReceiver<Act>, spare: &mut Option<Act>) -> Option<Act> {
    let mut act = match spare.take() {
        Some(act) => act,
        None => acts.recv().await?,
    };
    while let Act::Motion(..) | Act::Point(..) | Act::Text(_) = act {
        match (&mut act, acts.try_recv()) {
            (Act::Motion(x, y), Ok(Act::Motion(dx, dy))) => (*x, *y) = (*x + dx, *y + dy),
            (Act::Point(x, y), Ok(Act::Point(nx, ny))) => (*x, *y) = (nx, ny),
            (Act::Text(text), Ok(Act::Text(more))) => text.push_str(&more),
            (_, Ok(other)) => {
                *spare = Some(other);
                break;
            }
            _ => break,
        }
    }
    Some(act)
}

/// Injeta neste computador, por ordem. Um gesto falhado não para os seguintes.
pub async fn inject(host: Arc<Host>, mut acts: UnboundedReceiver<Act>, problems: UnboundedSender<Input>) {
    let (mut spare, mut failing) = (None, false);
    while let Some(act) = next_act(&mut acts, &mut spare).await {
        let result = host.act(act).await;
        if result.is_err() != failing {
            failing = !failing;
            let text = result.err().map(|problem| format!("Não é possível usar o rato e o teclado deste computador: {problem:#}"));
            let _ = problems.send(Input::Problem(text.unwrap_or_default()));
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn late_motions_merge_but_clicks_stay_in_order() {
        let (send, mut acts) = tokio::sync::mpsc::unbounded_channel();
        for act in [Act::Motion(1.0, 1.0), Act::Motion(2.0, 0.0), Act::Button(272, true), Act::Motion(1.0, 0.0)] {
            send.send(act).unwrap();
        }
        drop(send);
        let (mut spare, mut seen) = (None, vec![]);
        while let Some(act) = next_act(&mut acts, &mut spare).await {
            seen.push(act);
        }
        assert_eq!(seen, [Act::Motion(3.0, 1.0), Act::Button(272, true), Act::Motion(1.0, 0.0)]);
    }
}
