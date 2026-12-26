/// Junta um H.264 contínuo em imagens completas. O `screenrecord` não as separa.
#[derive(Default)]
pub struct Splitter {
    pending: Vec<u8>,
}

const START: [u8; 4] = [0, 0, 0, 1];

/// Imagem completa e se se pode começar a ver por ela.
pub type Picture = (bool, Vec<u8>);

fn starts(data: &[u8]) -> impl Iterator<Item = usize> + '_ {
    data.windows(4).enumerate().filter(|(_, bytes)| *bytes == START).map(|(at, _)| at)
}

fn kind(data: &[u8], at: usize) -> u8 {
    data.get(at + 4).map_or(0, |byte| byte & 31)
}

const PICTURE: u8 = 1;
const KEY_PICTURE: u8 = 5;

impl Splitter {
    pub fn push(&mut self, data: &[u8]) -> Vec<Picture> {
        self.pending.extend(data);
        let mut found = vec![];
        // Uma imagem acaba onde começa a unidade seguinte.
        while let Some(end) = self.end_of_first() {
            let rest = self.pending.split_off(end);
            found.extend(self.take());
            self.pending = rest;
        }
        found
    }

    fn end_of_first(&self) -> Option<usize> {
        let mut seen = false;
        for at in starts(&self.pending) {
            if seen {
                return Some(at);
            }
            seen = matches!(kind(&self.pending, at), PICTURE | KEY_PICTURE);
        }
        None
    }

    /// Passou o silêncio de `QUIET`: o que há é uma imagem inteira.
    pub fn flush(&mut self) -> Option<Picture> {
        let ready = starts(&self.pending).any(|at| matches!(kind(&self.pending, at), PICTURE | KEY_PICTURE));
        if ready { self.take() } else { None }
    }

    fn take(&mut self) -> Option<Picture> {
        let data = std::mem::take(&mut self.pending);
        let key = starts(&data).any(|at| kind(&data, at) == KEY_PICTURE);
        (!data.is_empty()).then_some((key, data))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn whole_pictures_only() {
        let unit = |kind: u8| [&[0, 0, 0, 1, kind][..], &[9; 20]].concat();
        let stream = [unit(0x67), unit(0x68), unit(0x65), unit(0x41), unit(0x41)].concat();
        let (mut splitter, mut pictures) = (Splitter::default(), vec![]);
        for part in stream.chunks(7) {
            pictures.extend(splitter.push(part));
        }
        assert_eq!(pictures.len(), 2);
        pictures.extend(splitter.flush());
        assert_eq!(pictures.iter().map(|(key, data)| (*key, data.len())).collect::<Vec<_>>(), [(true, 75), (false, 25), (false, 25)]);
        assert!(splitter.flush().is_none());
    }
}
