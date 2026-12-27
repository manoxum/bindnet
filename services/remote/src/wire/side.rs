//! A borda do ecrã e o que segue ao entrar por ela.

/// Borda do ecrã, com o número que segue em ENTER.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum Side {
    Left = 0,
    Right = 1,
    Top = 2,
    Bottom = 3,
}

impl Side {
    pub fn from_name(name: &str) -> Option<Side> {
        Some(match name {
            "left" => Side::Left,
            "right" => Side::Right,
            "top" => Side::Top,
            "bottom" => Side::Bottom,
            _ => return None,
        })
    }

    fn from_byte(byte: u8) -> Option<Side> {
        [Side::Left, Side::Right, Side::Top, Side::Bottom].get(byte as usize).copied()
    }

    pub fn opposite(self) -> Side {
        match self {
            Side::Left => Side::Right,
            Side::Right => Side::Left,
            Side::Top => Side::Bottom,
            Side::Bottom => Side::Top,
        }
    }

    pub fn vertical(self) -> bool {
        matches!(self, Side::Left | Side::Right)
    }
}

/// `screen`: o monitor em que se entra; só segue para quem anunciou os seus.
pub fn enter(side: Side, position: u16, screen: Option<u8>) -> Vec<u8> {
    let [a, b] = position.to_be_bytes();
    [side as u8, a, b].into_iter().chain(screen).collect()
}

pub fn read_enter(data: &[u8]) -> Option<(Side, u16, Option<u8>)> {
    let &[side, a, b, ref screen @ ..] = data else { return None };
    (screen.len() <= 1).then_some(())?;
    Some((Side::from_byte(side)?, u16::from_be_bytes([a, b]), screen.first().copied()))
}
