use anyhow::{Result, ensure};
use tokio::io::{AsyncRead, AsyncReadExt};

/// Uma unidade saída do GStreamer: uma imagem ou um pacote de som.
pub struct Unit {
    pub key: bool,
    pub micros: u64,
    pub data: Vec<u8>,
}

pub enum Parcel {
    Unit(Unit),
    /// Descrição do formato, em texto.
    Caps(String),
}

const HEADER: usize = 62;
const BUFFER: u16 = 1;
const CAPS: u16 = 2;
/// Marca de «depende da imagem anterior».
const DELTA: u16 = 0x2000;
const MAX: usize = 32 << 20;

/// Lê o formato do `gdppay`, que separa as unidades sem atraso.
pub async fn read(from: &mut (impl AsyncRead + Unpin)) -> Result<Parcel> {
    loop {
        let mut header = [0; HEADER];
        from.read_exact(&mut header).await?;
        let short = |at: usize| u16::from_be_bytes([header[at], header[at + 1]]);
        let size = u32::from_be_bytes(header[6..10].try_into()?) as usize;
        ensure!(header[0] == 1 && size <= MAX, "saída inesperada do GStreamer");
        let mut data = vec![0; size];
        from.read_exact(&mut data).await?;
        match short(4) {
            BUFFER => {
                let nanos = u64::from_be_bytes(header[10..18].try_into()?);
                return Ok(Parcel::Unit(Unit { key: short(42) & DELTA == 0, micros: nanos / 1000, data }));
            }
            CAPS => return Ok(Parcel::Caps(String::from_utf8_lossy(&data).into_owned())),
            _ => {}
        }
    }
}

/// Valor inteiro de um campo como «width=(int)1920».
pub fn number(caps: &str, field: &str) -> Option<u32> {
    let rest = caps.split_once(&format!("{field}=(int)"))?.1;
    rest.split(|c: char| !c.is_ascii_digit()).next()?.parse().ok()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn splits_units() {
        let mut raw = vec![];
        for (kind, flags, data) in [(CAPS, 0, &b"video/x-h264, width=(int)1280, height=(int)720"[..]), (20574, 0, b"etiquetas"), (BUFFER, DELTA, b"abc")] {
            let mut header = [0; HEADER];
            header[0] = 1;
            header[4..6].copy_from_slice(&kind.to_be_bytes());
            header[6..10].copy_from_slice(&(data.len() as u32).to_be_bytes());
            header[10..18].copy_from_slice(&5_000_000u64.to_be_bytes());
            header[42..44].copy_from_slice(&flags.to_be_bytes());
            raw.extend(header);
            raw.extend(data);
        }
        let mut raw = &raw[..];
        let Parcel::Caps(caps) = read(&mut raw).await.unwrap() else { panic!() };
        assert_eq!((number(&caps, "width"), number(&caps, "height")), (Some(1280), Some(720)));
        let Parcel::Unit(unit) = read(&mut raw).await.unwrap() else { panic!() };
        assert_eq!((unit.key, unit.micros, &unit.data[..]), (false, 5000, &b"abc"[..]));
    }
}
