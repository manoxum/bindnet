use std::collections::HashMap;

use ashpd::zbus::{Connection, zvariant::OwnedValue};

use super::super::edge::Area;

type Props = HashMap<String, OwnedValue>;
type Name = (String, String, String, String);
type Mode = (String, i32, i32, f64, f64, Vec<f64>, Props);
type State = (u32, Vec<(Name, Vec<Mode>, Props)>, Vec<(i32, i32, f64, u32, bool, Vec<Name>, Props)>, Props);

/// Tamanho do conjunto de ecrãs, em píxeis lógicos.
pub async fn screen_size() -> Option<(u32, u32)> {
    let area = Area::around(mutter().await.ok()?)?;
    Some((area.width as u32, area.height as u32))
}

/// O Mutter (GNOME) diz os ecrãs sem pedir autorização.
async fn mutter() -> ashpd::zbus::Result<Vec<Area>> {
    const NAME: &str = "org.gnome.Mutter.DisplayConfig";
    let bus = Connection::session().await?;
    let reply = bus.call_method(Some(NAME), "/org/gnome/Mutter/DisplayConfig", Some(NAME), "GetCurrentState", &()).await?;
    let (_, monitors, logical, _): State = reply.body().deserialize()?;
    let zone = |(x, y, scale, transform, _, names, _): &(i32, i32, f64, u32, bool, Vec<Name>, Props)| {
        let (.., modes, _) = monitors.iter().find(|(name, ..)| names.first() == Some(name))?;
        let (_, w, h, ..) = modes.iter().find(|mode| mode.6.contains_key("is-current"))?;
        let (w, h) = if transform % 2 == 1 { (h, w) } else { (w, h) };
        Some(Area { x: (*x).into(), y: (*y).into(), width: f64::from(*w) / scale, height: f64::from(*h) / scale })
    };
    Ok(logical.iter().filter_map(zone).collect())
}
