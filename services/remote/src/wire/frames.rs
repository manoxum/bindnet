//! Tipos de moldura e conteúdos binários. Inteiros em big-endian.

pub const HELLO: u8 = 1;
pub const PING: u8 = 2;
pub const PONG: u8 = 3;
pub const ENTER: u8 = 10;
pub const LEAVE: u8 = 11;
pub const MOTION: u8 = 12;
pub const BUTTON: u8 = 13;
pub const SCROLL: u8 = 14;
pub const KEY: u8 = 15;
pub const HELD: u8 = 16;
pub const TEXT: u8 = 17;
pub const CLIPBOARD: u8 = 20;
pub const CLIPBOARD_REQUEST: u8 = 21;
pub const OFFER: u8 = 30;
pub const ANSWER: u8 = 31;
pub const CHUNK: u8 = 32;
pub const ACK: u8 = 33;
pub const END: u8 = 34;
pub const VIEW: u8 = 40;
pub const VIEW_STOP: u8 = 41;
pub const VIEW_INFO: u8 = 42;
pub const VIDEO: u8 = 43;
pub const AUDIO: u8 = 44;
pub const POINTER: u8 = 45;
/// O computador principal pede ao outro nó que se torne um monitor extra dele.
pub const SHOW_MONITOR: u8 = 46;

/// Maior moldura cifrada aceite.
pub const MAX_FRAME: usize = 4 << 20;
pub const MAX_CLIPBOARD: usize = 1 << 20;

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

pub fn enter(side: Side, position: u16) -> Vec<u8> {
    let [a, b] = position.to_be_bytes();
    vec![side as u8, a, b]
}

pub fn read_enter(data: &[u8]) -> Option<(Side, u16)> {
    let &[side, a, b] = data else { return None };
    Some((Side::from_byte(side)?, u16::from_be_bytes([a, b])))
}

pub fn motion(dx: f32, dy: f32) -> Vec<u8> {
    [dx.to_be_bytes(), dy.to_be_bytes()].concat()
}

pub fn read_motion(data: &[u8]) -> Option<(f32, f32)> {
    let (x, y) = halves(data)?;
    let (dx, dy) = (f32::from_be_bytes(x), f32::from_be_bytes(y));
    (dx.is_finite() && dy.is_finite()).then_some((dx, dy))
}

fn halves(data: &[u8]) -> Option<([u8; 4], [u8; 4])> {
    (data.len() == 8).then(|| (data[..4].try_into().unwrap(), data[4..].try_into().unwrap()))
}

pub fn scroll(dx: i32, dy: i32) -> Vec<u8> {
    [dx.to_be_bytes(), dy.to_be_bytes()].concat()
}

pub fn read_scroll(data: &[u8]) -> Option<(i32, i32)> {
    let (x, y) = halves(data)?;
    Some((i32::from_be_bytes(x), i32::from_be_bytes(y)))
}

/// Serve KEY e BUTTON.
pub fn code(code: u16, down: bool) -> Vec<u8> {
    let [a, b] = code.to_be_bytes();
    vec![a, b, down as u8]
}

pub fn read_code(data: &[u8]) -> Option<(u16, bool)> {
    let &[a, b, down] = data else { return None };
    Some((u16::from_be_bytes([a, b]), down != 0))
}

pub fn codes(codes: impl IntoIterator<Item = u16>) -> Vec<u8> {
    codes.into_iter().flat_map(u16::to_be_bytes).collect()
}

pub fn read_codes(data: &[u8]) -> Vec<u16> {
    data.chunks_exact(2).map(|pair| u16::from_be_bytes([pair[0], pair[1]])).collect()
}

pub fn read_pointer(data: &[u8]) -> Option<(u16, u16)> {
    (data.len() == 4).then(|| (u16::from_be_bytes([data[0], data[1]]), u16::from_be_bytes([data[2], data[3]])))
}

pub fn chunk(id: u32, offset: u64, data: &[u8]) -> Vec<u8> {
    let mut frame = Vec::with_capacity(12 + data.len());
    frame.extend(id.to_be_bytes());
    frame.extend(offset.to_be_bytes());
    frame.extend(data);
    frame
}

/// Serve CHUNK e ACK (sem dados).
pub fn read_chunk(frame: &[u8]) -> Option<(u32, u64, &[u8])> {
    let (id, rest) = frame.split_first_chunk::<4>()?;
    let (offset, data) = rest.split_first_chunk::<8>()?;
    Some((u32::from_be_bytes(*id), u64::from_be_bytes(*offset), data))
}

pub fn video(key: bool, micros: u64, data: &[u8]) -> Vec<u8> {
    [&[key as u8][..], &micros.to_be_bytes(), data].concat()
}

pub fn audio(micros: u64, data: &[u8]) -> Vec<u8> {
    [&micros.to_be_bytes()[..], data].concat()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_bad_input() {
        assert!(read_motion(&motion(f32::NAN, 0.0)).is_none());
        assert!(read_enter(&[9, 0, 0]).is_none());
        assert!(read_chunk(&[0; 11]).is_none());
        assert!(read_code(&[0, 30]).is_none());
        assert_eq!(read_scroll(&scroll(-120, 240)), Some((-120, 240)));
        assert_eq!(read_codes(&codes([29, 272])), [29, 272]);
    }
}
