//! Põe o monitor virtual do lado escolhido na grelha, só enquanto a sessão durar
//! (configuração temporária do GNOME, que não fica gravada).
use std::collections::HashMap;

use anyhow::{Context, Result};
use zbus::Connection;
use zbus::zvariant::Value;

use super::mirror::{self, DISPLAY, Logical, Monitor, PATH};
use crate::wire::frames::Side;

/// Não grava: acaba com o monitor.
const TEMPORARY: u32 = 1;

/// x, y, largura e altura no ambiente de trabalho.
pub type Rect = (i32, i32, i32, i32);

pub async fn beside(name: &str, side: Side) -> Result<()> {
    rearrange(|names, rects| {
        let ours = names.iter().position(|other| other.iter().any(|monitor| monitor == name))?;
        Some(arrange(rects, ours, side))
    })
    .await
}

/// Lê a disposição, deixa `decide` escolher as posições e aplica-as, se mudarem.
pub async fn rearrange(decide: impl FnOnce(&[Vec<String>], &[Rect]) -> Option<Vec<(i32, i32)>>) -> Result<()> {
    let bus = Connection::session().await?;
    let (serial, monitors, logical) = mirror::state(&bus).await?;
    let rects = logical.iter().map(|screen| rect(screen, &monitors)).collect::<Result<Vec<_>>>()?;
    let names: Vec<Vec<String>> = logical.iter().map(|screen| screen.5.iter().map(|monitor| monitor.0.clone()).collect()).collect();
    let Some(spots) = decide(&names, &rects) else { return Ok(()) };
    if spots.iter().zip(&rects).all(|(spot, rect)| *spot == (rect.0, rect.1)) {
        return Ok(());
    }
    let layout = logical
        .iter()
        .zip(spots)
        .map(|((_, _, scale, transform, primary, outputs, _), (x, y))| {
            let outputs = outputs.iter().map(|monitor| Ok((monitor.0.clone(), current_mode(&monitor.0, &monitors)?.0.clone(), HashMap::new())));
            Ok((x, y, *scale, *transform, *primary, outputs.collect::<Result<Vec<(String, String, HashMap<&str, Value>)>>>()?))
        })
        .collect::<Result<Vec<_>>>()?;
    bus.call_method(Some(DISPLAY), PATH, Some(DISPLAY), "ApplyMonitorsConfig", &(serial, TEMPORARY, layout, HashMap::<&str, Value>::new())).await?;
    Ok(())
}

fn current_mode<'a>(name: &str, monitors: &'a [Monitor]) -> Result<&'a mirror::Mode> {
    let monitor = monitors.iter().find(|monitor| monitor.0.0 == name).context("monitor sem descrição")?;
    monitor.1.iter().find(|mode| mode.6.contains_key("is-current")).context("monitor sem modo atual")
}

fn rect(screen: &Logical, monitors: &[Monitor]) -> Result<Rect> {
    let (x, y, scale, transform, _, names, _) = screen;
    let mode = current_mode(&names.first().context("ecrã sem monitor")?.0, monitors)?;
    let (width, height) = ((f64::from(mode.1) / scale).round() as i32, (f64::from(mode.2) / scale).round() as i32);
    // Transformações ímpares são rotações de um quarto de volta.
    Ok(if transform % 2 == 1 { (*x, *y, height, width) } else { (*x, *y, width, height) })
}

/// Posições com o monitor `ours` encostado ao lado pedido do ecrã mais extremo desse lado.
/// O GNOME exige que a disposição comece em (0, 0).
fn arrange(rects: &[Rect], ours: usize, side: Side) -> Vec<(i32, i32)> {
    let mut spots: Vec<(i32, i32)> = rects.iter().map(|rect| (rect.0, rect.1)).collect();
    let others = rects.iter().enumerate().filter(|(index, _)| *index != ours).map(|(_, rect)| *rect);
    let edge = others.min_by_key(|&(x, y, width, height)| match side {
        Side::Left => x,
        Side::Right => -(x + width),
        Side::Top => y,
        Side::Bottom => -(y + height),
    });
    let Some((x, y, width, height)) = edge else { return spots };
    let (_, _, own_width, own_height) = rects[ours];
    spots[ours] = match side {
        Side::Left => (x - own_width, y),
        Side::Right => (x + width, y),
        Side::Top => (x, y - own_height),
        Side::Bottom => (x, y + height),
    };
    let (left, top) = (spots.iter().map(|spot| spot.0).min().unwrap_or(0), spots.iter().map(|spot| spot.1).min().unwrap_or(0));
    spots.iter().map(|(x, y)| (x - left, y - top)).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn goes_to_the_chosen_side() {
        let screens = [(0, 0, 1920, 1080), (1920, 0, 800, 600)];
        assert_eq!(arrange(&screens, 1, Side::Left), [(800, 0), (0, 0)]);
        assert_eq!(arrange(&screens, 1, Side::Right), [(0, 0), (1920, 0)]);
        assert_eq!(arrange(&screens, 1, Side::Top), [(0, 600), (0, 0)]);
        assert_eq!(arrange(&screens, 1, Side::Bottom), [(0, 0), (0, 1080)]);
        assert_eq!(arrange(&screens[..1], 0, Side::Left), [(0, 0)]);
    }
}
