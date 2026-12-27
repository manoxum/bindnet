//! Geometria: onde o cursor entra num ecrã e por que borda sai dele.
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
    pub fn along(&self, side: Side, x: f64, y: f64) -> f64 {
        let at = if side.vertical() { (y - self.y) / self.height } else { (x - self.x) / self.width };
        at.clamp(0.0, 0.9999)
    }

    /// Ponto junto à borda, do lado de dentro.
    pub fn inside(&self, side: Side, at: f64) -> (f64, f64) {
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

/// O cursor dentro do outro nó, seguido deste lado.
#[derive(Debug)]
pub struct Visit {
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
        Visit { width, height, x, y, push, pushed: 0.0 }
    }

    pub fn position(&self) -> (f64, f64) {
        (self.x, self.y)
    }

    /// Move o cursor; devolve a borda por onde se está a sair e a posição nela (0 a 1).
    /// Quem decide se há alguma coisa desse lado é quem chama.
    pub fn step(&mut self, dx: f64, dy: f64) -> Option<(Side, f64)> {
        let (x, y) = (self.x + dx, self.y + dy);
        let beyond = [(Side::Left, -x), (Side::Right, x - (self.width - 1.0)), (Side::Top, -y), (Side::Bottom, y - (self.height - 1.0))];
        let (side, over) = beyond.into_iter().max_by(|a, b| a.1.total_cmp(&b.1))?;
        self.pushed = if over > 0.0 { self.pushed + over } else { 0.0 };
        (self.x, self.y) = (x.clamp(0.0, self.width - 1.0), y.clamp(0.0, self.height - 1.0));
        let at = if side.vertical() { self.y / self.height } else { self.x / self.width };
        (self.pushed > self.push).then_some((side, at))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn leaves_by_the_side_it_pushes() {
        let mut visit = Visit::enter(Side::Left, 1920.0, 1080.0, 0.5, 0.0);
        assert_eq!(visit.step(1000.0, 0.0), None);
        assert_eq!(visit.step(5000.0, 0.0).map(|out| out.0), Some(Side::Right));
        let (side, at) = visit.step(-2000.0, 0.0).expect("saiu pela esquerda");
        assert!(side == Side::Left && (at - 0.5).abs() < 0.01);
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
