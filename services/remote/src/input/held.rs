use std::collections::BTreeSet;

use super::Act;
use crate::wire::frames::{self, BUTTON, ENTER, HELD, KEY, LEAVE, MOTION, POINTER, SCROLL, TEXT};

/// Primeiro código evdev de botão de rato; abaixo são teclas.
const FIRST_BUTTON: u16 = 0x100;

/// Traduz as molduras de quem controla e lembra o que ficou premido, para nada ficar preso.
#[derive(Default)]
pub struct Held(BTreeSet<u16>);

fn press(code: u16, down: bool) -> Act {
    // Do 0x160 em diante voltam a ser teclas.
    if (FIRST_BUTTON..0x160).contains(&code) { Act::Button(code, down) } else { Act::Key(code, down) }
}

impl Held {
    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn contains(&self, any: &[u16]) -> bool {
        any.iter().any(|code| self.0.contains(code))
    }

    pub fn buttons(&self) -> bool {
        self.0.range(FIRST_BUTTON..0x160).next().is_some()
    }

    pub fn set(&mut self, code: u16, down: bool) {
        if down {
            self.0.insert(code)
        } else {
            self.0.remove(&code)
        };
    }

    pub fn read(&mut self, kind: u8, data: &[u8]) -> Vec<Act> {
        let one = match kind {
            ENTER => frames::read_enter(data).map(|(side, at, screen)| {
                let at = f64::from(at) / 65535.0;
                screen.map_or(Act::Enter(side, at), |index| Act::EnterScreen(index, side, at))
            }),
            MOTION => frames::read_motion(data).map(|(dx, dy)| Act::Motion(dx, dy)),
            POINTER => frames::read_pointer(data).map(|(x, y)| Act::Point(f64::from(x) / 65535.0, f64::from(y) / 65535.0)),
            SCROLL => frames::read_scroll(data).map(|(dx, dy)| Act::Scroll(dx.clamp(-12000, 12000), dy.clamp(-12000, 12000))),
            TEXT => String::from_utf8(data.to_vec()).ok().map(Act::Text),
            KEY | BUTTON => frames::read_code(data).map(|(code, down)| {
                self.set(code, down);
                press(code, down)
            }),
            HELD => return self.become_(frames::read_codes(data).into_iter().collect()),
            LEAVE => return self.release(),
            _ => None,
        };
        one.into_iter().collect()
    }

    fn become_(&mut self, wanted: BTreeSet<u16>) -> Vec<Act> {
        let gone = self.0.difference(&wanted).map(|&code| press(code, false));
        let acts = gone.chain(wanted.difference(&self.0).map(|&code| press(code, true))).collect();
        self.0 = wanted;
        acts
    }

    /// Larga tudo.
    pub fn release(&mut self) -> Vec<Act> {
        self.become_(BTreeSet::new())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn nothing_stays_pressed() {
        let mut held = Held::default();
        assert_eq!(held.read(KEY, &frames::code(29, true)), [Act::Key(29, true)]);
        assert_eq!(held.read(BUTTON, &frames::code(272, true)), [Act::Button(272, true)]);
        assert!(held.buttons());
        // Mudança de canal: o Ctrl foi largado e o Shift premido entretanto.
        assert_eq!(held.read(HELD, &frames::codes([42, 272])), [Act::Key(29, false), Act::Key(42, true)]);
        assert_eq!(held.read(LEAVE, &[]), [Act::Key(42, false), Act::Button(272, false)]);
        assert!(held.is_empty());
    }
}
