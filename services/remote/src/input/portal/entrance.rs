//! Pôr o cursor onde se entra, só com movimentos relativos.
use crate::wire::frames::Side;
use crate::wire::messages::Monitor;

/// Um passo grande só vai até ao fim do ecrã onde o cursor está; o pequeno passa ao seguinte.
const FAR: f64 = 30000.0;
const NEXT: f64 = 8.0;
const SCREENS: usize = 4;

/// O portal não aceita posições absolutas em todos os ecrãs: encosta-se o cursor a um canto e
/// anda-se a partir daí. Nunca ao de cima à esquerda, que no GNOME abre a vista geral.
pub fn whole(side: Side, at: f64, width: f64, height: f64) -> Vec<(f64, f64)> {
    let x = if side == Side::Left { -1.0 } else { 1.0 };
    let y = if side == Side::Top { -1.0 } else { 1.0 };
    let mut steps = vec![];
    for _ in 0..SCREENS {
        steps.extend([(x * FAR, 0.0), (x * NEXT, 0.0), (0.0, y * FAR), (0.0, y * NEXT)]);
    }
    // Fica a dois píxeis da borda, para o próximo movimento não a empurrar.
    steps.push(if side.vertical() { (-x * 2.0, (at - 1.0) * height) } else { ((at - 1.0) * width, -y * 2.0) });
    steps
}

/// Num monitor certo: encosta-se ao canto de baixo à direita do ambiente (o monitor mais à
/// direita) e anda-se daí até lá.
pub fn screen(monitors: &[Monitor], index: usize, side: Side, at: f64) -> Vec<(f64, f64)> {
    let right = |m: &Monitor| m.x + m.width as i32;
    let bottom = |m: &Monitor| m.y + m.height as i32;
    let (Some(target), Some(corner)) = (monitors.get(index), monitors.iter().max_by_key(|m| (right(m), bottom(m)))) else { return vec![] };
    let mut steps = vec![];
    for _ in 0..SCREENS {
        steps.extend([(FAR, 0.0), (NEXT, 0.0), (0.0, FAR), (0.0, NEXT)]);
    }
    let (width, height) = (f64::from(target.width), f64::from(target.height));
    let (x, y) = match side {
        Side::Left => (2.0, at * height),
        Side::Right => (width - 3.0, at * height),
        Side::Top => (at * width, 2.0),
        Side::Bottom => (at * width, height - 3.0),
    };
    let from = (f64::from(right(corner) - 1), f64::from(bottom(corner) - 1));
    steps.push((f64::from(target.x) + x - from.0, f64::from(target.y) + y - from.1));
    steps
}
