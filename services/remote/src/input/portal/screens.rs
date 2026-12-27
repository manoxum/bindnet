use std::collections::HashMap;

use ashpd::zbus::{Connection, zvariant::OwnedValue};

use super::super::edge::Area;
use crate::wire::messages::Monitor;

type Props = HashMap<String, OwnedValue>;
type Name = (String, String, String, String);
type Mode = (String, i32, i32, f64, f64, Vec<f64>, Props);
type State = (u32, Vec<(Name, Vec<Mode>, Props)>, Vec<(i32, i32, f64, u32, bool, Vec<Name>, Props)>, Props);

/// Tamanho do conjunto de ecrãs, em píxeis lógicos.
pub async fn screen_size() -> Option<(u32, u32)> {
    let area = Area::around(monitors().await.iter().map(area_of))?;
    Some((area.width as u32, area.height as u32))
}

pub fn area_of(monitor: &Monitor) -> Area {
    Area { x: monitor.x.into(), y: monitor.y.into(), width: monitor.width.into(), height: monitor.height.into() }
}

/// Os monitores que o sistema tem agora; vazio se não os disser.
pub async fn monitors() -> Vec<Monitor> {
    mutter().await.unwrap_or_default()
}

/// O Mutter (GNOME) diz os ecrãs sem pedir autorização.
async fn mutter() -> ashpd::zbus::Result<Vec<Monitor>> {
    const NAME: &str = "org.gnome.Mutter.DisplayConfig";
    let bus = Connection::session().await?;
    let reply = bus.call_method(Some(NAME), "/org/gnome/Mutter/DisplayConfig", Some(NAME), "GetCurrentState", &()).await?;
    let (_, monitors, logical, _): State = reply.body().deserialize()?;
    let zone = |(x, y, scale, transform, primary, names, _): &(i32, i32, f64, u32, bool, Vec<Name>, Props)| {
        let (name, modes, _) = monitors.iter().find(|(name, ..)| names.first() == Some(name))?;
        let (_, w, h, ..) = modes.iter().find(|mode| mode.6.contains_key("is-current"))?;
        let (w, h) = if transform % 2 == 1 { (h, w) } else { (w, h) };
        let size = |side: i32| (f64::from(side) / scale).round() as u32;
        Some(Monitor { name: name.0.clone(), x: *x, y: *y, width: size(*w), height: size(*h), primary: *primary })
    };
    Ok(logical.iter().filter_map(zone).collect())
}
