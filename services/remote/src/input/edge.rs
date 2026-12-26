//! Geometria: que nó está atrás de cada ponto de uma borda e quando o cursor volta.
use crate::wire::frames::Side;

/// Retângulo que envolve os ecrãs de um computador.
#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Area {
    pub x: f64,
    pub y: f64,
    pub width: f64,
    pub height: f64,
}

impl Area {
    /// O retângulo que envolve todos; `None` sem ecrãs.
    #[cfg(any(target_os = "linux", test))]
    pub fn around(zones: impl IntoIterator<Item = Area>) -> Option<Area> {
        zones.into_iter().reduce(|a, b| {
            let (x, y) = (a.x.min(b.x), a.y.min(b.y));
            Area { x, y, width: (a.x + a.width).max(b.x + b.width) - x, height: (a.y + a.height).max(b.y + b.height) - y }
        })
    }

    /// Posição ao longo de uma borda, de 0 a 1.
    fn along(&self, side: Side, x: f64, y: f64) -> f64 {
        let at = if side.vertical() { (y - self.y) / self.height } else { (x - self.x) / self.width };
        at.clamp(0.0, 0.9999)
    }

    /// Ponto junto à borda, do lado de dentro.
    fn inside(&self, side: Side, at: f64) -> (f64, f64) {
        const MARGIN: f64 = 2.0;
        let (x, y) = (self.x + at * self.width, self.y + at * self.height);
        match side {
            Side::Left => (self.x + MARGIN, y),
            Side::Right => (self.x + self.width - 1.0 - MARGIN, y),
            Side::Top => (x, self.y + MARGIN),
            Side::Bottom => (x, self.y + self.height - 1.0 - MARGIN),
        }
    }
}

/// O troço de uma borda que leva a um nó: vários nós dividem-na em partes iguais.
#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Slot {
    pub side: Side,
    pub index: usize,
    pub count: usize,
}

impl Slot {
    /// Troço e posição dentro dele (0 a 1) para um ponto da borda.
    pub fn at(area: &Area, side: Side, count: usize, x: f64, y: f64) -> (Slot, f64) {
        let along = area.along(side, x, y) * count as f64;
        (Slot { side, index: along as usize, count }, along.fract())
    }

    /// Ponto deste computador para onde volta quem sai do outro nó na posição `at`.
    pub fn back(&self, area: &Area, at: f64) -> (f64, f64) {
        area.inside(self.side, (self.index as f64 + at) / self.count as f64)
    }
}

/// O cursor dentro do outro nó, seguido deste lado.
#[derive(Debug)]
pub struct Visit {
    /// Borda do outro nó por onde se entrou e se volta a sair.
    door: Side,
    width: f64,
    height: f64,
    x: f64,
    y: f64,
    /// Quanto se tem de empurrar para lá da borda para voltar.
    push: f64,
    pushed: f64,
}

impl Visit {
    pub fn enter(door: Side, width: f64, height: f64, at: f64, push: f64) -> Visit {
        let (x, y) = Area { x: 0.0, y: 0.0, width, height }.inside(door, at);
        Visit { door, width, height, x, y, push, pushed: 0.0 }
    }

    /// Move o cursor; devolve a posição na borda (0 a 1) quando ele volta a este lado.
    pub fn step(&mut self, dx: f64, dy: f64) -> Option<f64> {
        let (x, y) = (self.x + dx, self.y + dy);
        let beyond = match self.door {
            Side::Left => -x,
            Side::Right => x - (self.width - 1.0),
            Side::Top => -y,
            Side::Bottom => y - (self.height - 1.0),
        };
        self.pushed = if beyond > 0.0 { self.pushed + beyond } else { 0.0 };
        (self.x, self.y) = (x.clamp(0.0, self.width - 1.0), y.clamp(0.0, self.height - 1.0));
        let at = if self.door.vertical() { self.y / self.height } else { self.x / self.width };
        (self.pushed > self.push).then_some(at)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const SCREEN: Area = Area { x: 0.0, y: 0.0, width: 3840.0, height: 1080.0 };

    #[test]
    fn neighbours_split_an_edge() {
        let (slot, at) = Slot::at(&SCREEN, Side::Right, 2, 3840.0, 810.0);
        assert_eq!((slot.index, at), (1, 0.5));
        assert_eq!(slot.back(&SCREEN, 0.5), (3837.0, 810.0));
        assert_eq!(Slot::at(&SCREEN, Side::Top, 1, 960.0, 0.0).1, 0.25);
        // Fora dos limites (arredondamentos do sistema) fica no último troço.
        assert_eq!(Slot::at(&SCREEN, Side::Right, 2, 3840.0, 5000.0).0.index, 1);
    }

    #[test]
    fn returns_only_through_the_door() {
        let mut visit = Visit::enter(Side::Left, 1920.0, 1080.0, 0.5, 0.0);
        assert_eq!(visit.step(5000.0, 0.0), None);
        assert_eq!(visit.step(0.0, 5000.0), None);
        assert_eq!(visit.step(-1900.0, 0.0), None);
        let at = visit.step(-50.0, 0.0).expect("saiu pela esquerda");
        assert!(at > 0.99);
    }

    #[test]
    fn a_phone_needs_a_push() {
        // A aceleração do Android afasta o cursor verdadeiro do calculado.
        let mut visit = Visit::enter(Side::Bottom, 1080.0, 2400.0, 0.0, 100.0);
        assert_eq!(visit.step(0.0, 60.0), None);
        assert!(visit.step(0.0, 60.0).is_some());
        let mut visit = Visit::enter(Side::Bottom, 1080.0, 2400.0, 0.0, 100.0);
        visit.step(0.0, 60.0);
        visit.step(0.0, -5.0);
        assert_eq!(visit.step(0.0, 60.0), None);
    }

    #[test]
    fn area_covers_every_screen() {
        let zone = |x, y| Area { x, y, width: 100.0, height: 50.0 };
        assert_eq!(Area::around([zone(0.0, 0.0), zone(100.0, -20.0)]), Some(Area { x: 0.0, y: -20.0, width: 200.0, height: 70.0 }));
        assert_eq!(Area::around([]), None);
    }
}
