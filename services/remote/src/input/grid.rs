//! A grelha à volta deste computador, que está em (0, 0): que célula se segue.
use crate::wire::frames::Side;

pub type Cell = (i64, i64);
pub const HOME: Cell = (0, 0);

/// Célula de um nó; um painel antigo só manda a borda e a ordem nela.
pub fn cell(x: i64, y: i64, side: &str, position: i64) -> Option<Cell> {
    if (x, y) != HOME {
        return Some((x, y));
    }
    let far = position.max(0) + 1;
    Some(match Side::from_name(side)? {
        Side::Left => (-far, 0),
        Side::Right => (far, 0),
        Side::Top => (0, -far),
        Side::Bottom => (0, far),
    })
}

/// A célula a seguir a `from` na direção `side`, entre as que há: primeiro a mesma fila,
/// depois a mais perto. Saltam-se assim os buracos e os nós desligados. `along` (0 a 1) é
/// a altura em que se saiu, que desempata entre as duas filas ao lado.
pub fn next(cells: impl IntoIterator<Item = Cell>, from: Cell, side: Side, along: f64) -> Option<Cell> {
    let measure = |(x, y): Cell| match side {
        Side::Left => (from.0 - x, y - from.1),
        Side::Right => (x - from.0, y - from.1),
        Side::Top => (from.1 - y, x - from.0),
        Side::Bottom => (y - from.1, x - from.0),
    };
    let half = if along < 0.5 { -1 } else { 1 };
    cells.into_iter().filter(|cell| measure(*cell).0 > 0).min_by_key(|cell| {
        let (ahead, aside) = measure(*cell);
        (aside.abs(), ahead, aside.signum() != half)
    })
}

/// Parte de cada borda, junto aos cantos, por onde se passa em diagonal.
const CORNER: f64 = 0.05;

/// Para onde se vai ao sair por `side` à altura `at`, e a altura por onde se entra lá. Junto
/// a um canto vai-se para o nó em diagonal, se houver: entra-se pelo canto oposto.
pub fn step(cells: impl IntoIterator<Item = Cell>, from: Cell, side: Side, at: f64) -> Option<(Cell, f64)> {
    let cells: Vec<Cell> = cells.into_iter().collect();
    let end = if at < CORNER {
        -1
    } else if at > 1.0 - CORNER {
        1
    } else {
        0
    };
    if end != 0 {
        let toward = match side {
            Side::Left => (-1, end),
            Side::Right => (1, end),
            Side::Top => (end, -1),
            Side::Bottom => (end, 1),
        };
        if let Some(cell) = diagonal(&cells, from, toward) {
            return Some((cell, if end < 0 { 1.0 - CORNER / 2.0 } else { CORNER / 2.0 }));
        }
    }
    next(cells, from, side, at).map(|cell| (cell, at))
}

/// A célula mais perto no quadrante `toward`, preferindo a diagonal exata.
fn diagonal(cells: &[Cell], from: Cell, toward: (i64, i64)) -> Option<Cell> {
    let offset = |(x, y): Cell| ((x - from.0) * toward.0, (y - from.1) * toward.1);
    let quadrant = cells.iter().copied().filter(|cell| offset(*cell).0 > 0 && offset(*cell).1 > 0);
    quadrant.min_by_key(|cell| {
        let (x, y) = offset(*cell);
        (x.max(y), (x - y).abs())
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn walks_a_chain_both_ways() {
        // A <-> B <-> 0 <-> C <-> D
        let cells = [(-2, 0), (-1, 0), HOME, (1, 0), (2, 0)];
        let step = |from, side| next(cells, from, side, 0.5);
        assert_eq!(step(HOME, Side::Left), Some((-1, 0)));
        assert_eq!(step((-1, 0), Side::Left), Some((-2, 0)));
        assert_eq!(step((-2, 0), Side::Left), None);
        assert_eq!(step((-2, 0), Side::Right), Some((-1, 0)));
        assert_eq!(step(HOME, Side::Right), Some((1, 0)));
        assert_eq!(step((2, 0), Side::Left), Some((1, 0)));
        assert_eq!(step(HOME, Side::Top), None);
    }

    #[test]
    fn skips_gaps_and_finds_corners() {
        assert_eq!(next([(3, 0), (1, 1)], HOME, Side::Right, 0.5), Some((3, 0)));
        assert_eq!(next([(1, -1), (1, 1)], HOME, Side::Right, 0.2), Some((1, -1)));
        assert_eq!(next([(1, -1), (1, 1)], HOME, Side::Right, 0.8), Some((1, 1)));
        assert_eq!(next([HOME], (1, 1), Side::Left, 0.5), Some(HOME));
    }

    #[test]
    fn a_corner_leads_to_the_diagonal() {
        let cells = [HOME, (1, 0), (1, -1), (-1, 1)];
        // Canto de cima à direita: em diagonal; a meio da borda: na horizontal.
        assert_eq!(step(cells, HOME, Side::Right, 0.01).map(|to| to.0), Some((1, -1)));
        assert_eq!(step(cells, HOME, Side::Top, 0.99).map(|to| to.0), Some((1, -1)));
        assert_eq!(step(cells, HOME, Side::Right, 0.5), Some(((1, 0), 0.5)));
        assert_eq!(step(cells, HOME, Side::Bottom, 0.0).map(|to| to.0), Some((-1, 1)));
        // E volta-se pelo canto por onde se entrou.
        let (there, at) = step(cells, HOME, Side::Right, 0.01).unwrap();
        assert!(at > 0.95);
        assert_eq!(step(cells, there, Side::Left, at).map(|to| to.0), Some(HOME));
        // Canto sem diagonal: segue direito.
        assert_eq!(step([(1, 0)], HOME, Side::Right, 0.01), Some(((1, 0), 0.01)));
    }

    #[test]
    fn an_old_panel_only_sends_the_side() {
        assert_eq!(cell(0, 0, "left", 1), Some((-2, 0)));
        assert_eq!(cell(2, -1, "left", 0), Some((2, -1)));
        assert_eq!(cell(0, 0, "", 0), None);
    }
}
